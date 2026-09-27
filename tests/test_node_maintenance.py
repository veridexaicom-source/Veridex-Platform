"""Behavioural tests for ansible/roles/node-maintenance (Gate 23 C6).

Runs the real playbooks/maintain-node.yml with ansible-playbook against a
local connection and a fake `k3s` on PATH. The fake answers the MinIO
maintenance check with 200 or 412 per pod, tracks cordon state, simulates
healing, and logs every call, so each test asserts what was -- and was
not -- run against the cluster.

Needs ansible-playbook on PATH (Linux; CI installs it from
ansible/requirements-python.txt). Run: python3 tests/test_node_maintenance.py
"""
import os
import shutil
import subprocess
import sys
import tempfile
import textwrap
import unittest

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PLAYBOOK = os.path.join(REPO, "ansible", "playbooks", "maintain-node.yml")

MINIO = {"agent-1": "minio-0", "agent-2": "minio-1", "server-1": "minio-2", "server-2": "minio-3"}

FAKE_K3S = r"""#!/usr/bin/env bash
# Fake `k3s kubectl` for tests. State lives in $FAKE_STATE.
S="$FAKE_STATE"
echo "$*" >> "$S/calls.log"
shift  # kubectl
args="$*"
node_of() { case "$1" in minio-0) echo agent-1;; minio-1) echo agent-2;; minio-2) echo server-1;; minio-3) echo server-2;; esac; }
pod_on() { case "$1" in agent-1) echo minio-0;; agent-2) echo minio-1;; server-1) echo minio-2;; server-2) echo minio-3;; esac; }
case "$args" in
  "get node "*"-o jsonpath={.spec.unschedulable}")
    n=$(echo "$args" | awk '{print $3}')
    [ -f "$S/cordoned-$n" ] && echo -n true; exit 0;;
  *"--field-selector spec.nodeName="*",status.phase=Running -o jsonpath={.items[*].metadata.name}")
    n=$(echo "$args" | sed -E 's/.*spec.nodeName=([^,]+),.*/\1/')
    [ -f "$S/extra-pod-$n" ] && { echo -n "$(pod_on "$n") intruder"; exit 0; }
    [ -f "$S/evicted-$n" ] || echo -n "$(pod_on "$n")"; exit 0;;
  *"--field-selector spec.nodeName="*"containerStatuses[*].ready}")
    echo -n true; exit 0;;
  *"get pods -l app.kubernetes.io/name=minio -o jsonpath={.items[*].metadata.name}")
    if [ -f "$S/pod-list" ]; then echo -n "$(cat "$S/pod-list")"; else echo -n "minio-0 minio-1 minio-2 minio-3"; fi; exit 0;;
  "get --raw "*)
    pod=$(echo "$args" | sed -E 's#.*/pods/https:([^:]+):.*#\1#')
    echo "$args" | grep -q 'maintenance=true' || { echo "check without maintenance=true" >&2; exit 3; }
    # A Terminating pod still lists as phase Running, but the proxy cannot reach it.
    [ -f "$S/terminating-$(node_of "$pod")" ] && { echo 'Error from server: error trying to reach service' >&2; exit 1; }
    if [ -f "$S/heal-remaining" ]; then
      r=$(cat "$S/heal-remaining")
      if [ "$r" -gt 0 ] && [ "$pod" != minio-0 ]; then
        echo $((r-1)) > "$S/heal-remaining"
        echo 'Error from server: (412) Precondition Failed' >&2; exit 1
      fi
    fi
    grep -qx "$pod" "$S/refuse" 2>/dev/null && { echo 'Error from server: (412) Precondition Failed' >&2; exit 1; }
    exit 0;;
  "drain "*)
    n=$(echo "$args" | awk '{print $2}')
    if [ -f "$S/cordoned-$n" ]; then echo "node/$n already cordoned"; else touch "$S/cordoned-$n"; echo "node/$n cordoned"; fi
    p=$(pod_on "$n"); if [ -n "$p" ] && [ ! -f "$S/evicted-$n" ]; then touch "$S/evicted-$n"; echo "evicting pod veridex-object/$p"; fi
    echo "node/$n drained"; exit 0;;
  "uncordon "*)
    n=$(echo "$args" | awk '{print $2}')
    if [ -f "$S/cordoned-$n" ]; then rm -f "$S/cordoned-$n" "$S/evicted-$n"; echo "node/$n uncordoned"; else echo "node/$n already uncordoned"; fi
    exit 0;;
esac
echo "fake k3s: unhandled: $args" >&2; exit 99
"""

INVENTORY = textwrap.dedent("""\
    all:
      vars:
        ansible_connection: local
        ansible_become: false
        ansible_python_interpreter: "{python}"
        minio_storage_nodes: [agent-1, agent-2, server-1, server-2]
      children:
        k3s_servers:
          hosts:
            server-1: {{}}
            server-2: {{}}
            server-3: {{}}
        k3s_agents:
          hosts:
            agent-1: {{}}
            agent-2: {{}}
    """)


class NodeMaintenance(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.mkdtemp()
        self.state = os.path.join(self.dir, "state")
        os.mkdir(self.state)
        bindir = os.path.join(self.dir, "bin")
        os.mkdir(bindir)
        k3s = os.path.join(bindir, "k3s")
        with open(k3s, "w") as f:
            f.write(FAKE_K3S)
        os.chmod(k3s, 0o755)
        self.inv = os.path.join(self.dir, "hosts.yml")
        with open(self.inv, "w") as f:
            f.write(INVENTORY.format(python=sys.executable))
        cfg = os.path.join(self.dir, "ansible.cfg")
        with open(cfg, "w") as f:
            f.write("[defaults]\nhost_key_checking = False\n")
        self.env = dict(os.environ, FAKE_STATE=self.state, PATH=bindir + os.pathsep + os.environ["PATH"],
                        # NM_ROLES_PATH lets a mutation run point at a broken copy.
                        ANSIBLE_ROLES_PATH=os.environ.get("NM_ROLES_PATH", os.path.join(REPO, "ansible", "roles")),
                        ANSIBLE_CONFIG=cfg, ANSIBLE_HOST_KEY_CHECKING="False",
                        ANSIBLE_NOCOLOR="1", ANSIBLE_STDOUT_CALLBACK="default")

    def tearDown(self):
        shutil.rmtree(self.dir)

    def touch(self, name, content=""):
        with open(os.path.join(self.state, name), "w") as f:
            f.write(content)

    def run_play(self, node, action, **extra):
        cmd = ["ansible-playbook", "-i", self.inv, PLAYBOOK, "-e", f"maintain_node={node}",
               "-e", f"maintain_action={action}", "-e", "node_maintenance_heal_delay=0",
               "-e", "node_maintenance_ready_delay=0"]
        for k, v in extra.items():
            cmd += ["-e", f"{k}={v}"]
        r = subprocess.run(cmd, env=self.env, capture_output=True, text=True)
        return r.returncode, r.stdout + r.stderr

    def calls(self):
        p = os.path.join(self.state, "calls.log")
        if not os.path.exists(p):
            return []
        with open(p) as f:
            return f.read().splitlines()

    def drains(self):
        return [c for c in self.calls() if c.startswith("kubectl drain")]

    def recap_changed(self, out):
        line = [l for l in out.splitlines() if l.startswith("server-1") and "changed=" in l][-1]
        return int(line.split("changed=")[1].split()[0])

    # --- check ---------------------------------------------------------
    def test_check_allows_healthy_set_and_changes_nothing(self):
        rc, out = self.run_play("agent-1", "check")
        self.assertEqual(rc, 0, out)
        self.assertIn("MinIO allows taking agent-1 down", out)
        self.assertEqual(self.drains(), [])
        self.assertEqual(self.recap_changed(out), 0)

    def test_check_refuses_on_412(self):
        self.touch("refuse", "minio-0\n")
        rc, out = self.run_play("agent-1", "check")
        self.assertNotEqual(rc, 0)
        self.assertIn("MinIO refuses maintenance on agent-1", out)
        self.assertIn("412", out)

    # --- drain ---------------------------------------------------------
    def test_drain_runs_after_minio_agrees(self):
        rc, out = self.run_play("agent-1", "drain")
        self.assertEqual(rc, 0, out)
        self.assertEqual(len(self.drains()), 1)
        checks = [i for i, c in enumerate(self.calls()) if "maintenance=true" in c]
        drain_at = self.calls().index(self.drains()[0])
        self.assertTrue(checks and checks[-1] < drain_at, "the check must precede the drain")

    def test_drain_never_runs_when_minio_refuses(self):
        self.touch("refuse", "minio-2\n")
        rc, out = self.run_play("server-1", "drain")
        self.assertNotEqual(rc, 0)
        self.assertIn("MinIO refuses maintenance on server-1", out)
        self.assertEqual(self.drains(), [], "drain ran although MinIO returned 412")

    def test_second_minio_drain_refused_while_first_is_out(self):
        # Real MinIO answers 412 on every other pod once one domain is gone:
        # without the target's drives only two remain, below write quorum.
        self.assertEqual(self.run_play("agent-1", "drain")[0], 0)
        self.touch("refuse", "minio-1\nminio-2\nminio-3\n")
        rc, out = self.run_play("agent-2", "drain")
        self.assertNotEqual(rc, 0)
        self.assertIn("MinIO refuses maintenance on agent-2", out)
        self.assertEqual(len(self.drains()), 1, "a second MinIO domain was drained")

    def test_drain_refuses_when_pod_is_terminating(self):
        # Terminating pods still report phase Running and cannot be excluded
        # by field selector; the guard must fail closed on the dead proxy.
        self.touch("terminating-agent-1")
        rc, out = self.run_play("agent-1", "drain")
        self.assertNotEqual(rc, 0)
        self.assertIn("MinIO refuses maintenance on agent-1", out)
        self.assertEqual(self.drains(), [])

    def test_drain_refuses_ambiguous_pod_set(self):
        self.touch("extra-pod-agent-1")
        rc, out = self.run_play("agent-1", "drain")
        self.assertNotEqual(rc, 0)
        self.assertIn("Expected one running MinIO pod", out)
        self.assertEqual(self.drains(), [])

    def test_drain_refuses_uncordoned_minio_node_without_its_pod(self):
        self.touch("evicted-agent-1")  # not cordoned, but no MinIO pod running
        rc, out = self.run_play("agent-1", "drain")
        self.assertNotEqual(rc, 0)
        self.assertIn("Expected one running MinIO pod", out)
        self.assertEqual(self.drains(), [])

    def test_drain_is_idempotent(self):
        self.assertEqual(self.run_play("agent-1", "drain")[0], 0)
        rc, out = self.run_play("agent-1", "drain")
        self.assertEqual(rc, 0, out)
        self.assertEqual(len(self.drains()), 1, "a drained node was drained again")
        self.assertEqual(self.recap_changed(out), 0)

    def test_half_drained_minio_node_is_checked_then_drained(self):
        # Cordoned, but its MinIO pod still runs: an earlier drain stopped
        # part-way. That is not "already drained"; the guard must run.
        self.touch("cordoned-agent-1")
        rc, out = self.run_play("agent-1", "drain")
        self.assertEqual(rc, 0, out)
        self.assertTrue([c for c in self.calls() if "maintenance=true" in c], "guard skipped")
        self.assertEqual(len(self.drains()), 1)

    def test_half_drained_minio_node_still_refused(self):
        self.touch("cordoned-agent-1")
        self.touch("refuse", "minio-0\n")
        rc, out = self.run_play("agent-1", "drain")
        self.assertNotEqual(rc, 0)
        self.assertIn("MinIO refuses maintenance on agent-1", out)
        self.assertEqual(self.drains(), [])

    def test_non_minio_node_drains_without_minio_check(self):
        rc, out = self.run_play("server-3", "drain")
        self.assertEqual(rc, 0, out)
        self.assertEqual(len(self.drains()), 1)
        self.assertFalse([c for c in self.calls() if "maintenance=true" in c])

    # --- return --------------------------------------------------------
    def test_return_waits_for_healing(self):
        self.assertEqual(self.run_play("agent-1", "drain")[0], 0)
        self.touch("heal-remaining", "5")
        rc, out = self.run_play("agent-1", "return")
        self.assertEqual(rc, 0, out)
        self.assertIn("MinIO has finished healing", out)
        with open(os.path.join(self.state, "heal-remaining")) as f:
            self.assertEqual(f.read().strip(), "0")

    def test_return_fails_if_healing_never_finishes(self):
        self.assertEqual(self.run_play("agent-1", "drain")[0], 0)
        self.touch("heal-remaining", "100000")
        rc, out = self.run_play("agent-1", "return", node_maintenance_heal_retries=3)
        self.assertNotEqual(rc, 0)
        self.assertIn("Wait until every MinIO pod passes the maintenance check", out)
        self.assertNotIn("MinIO has finished healing", out)

    def test_return_refuses_with_fewer_than_four_pods(self):
        # Three pods all passing would prove nothing about the fourth drive.
        for pods in ["minio-0 minio-1 minio-2", ""]:
            self.touch("pod-list", pods)
            rc, out = self.run_play("agent-1", "return")
            self.assertNotEqual(rc, 0, repr(pods))
            self.assertIn("Expected four MinIO pods", out, repr(pods))
            self.assertNotIn("MinIO has finished healing", out)

    def test_return_is_idempotent(self):
        rc, out = self.run_play("agent-1", "return")
        self.assertEqual(rc, 0, out)
        self.assertEqual(self.recap_changed(out), 0)

    # --- input ---------------------------------------------------------
    def test_rejects_unknown_node_and_injection(self):
        for node in ["server-9", "agent-1; k3s kubectl delete ns veridex-object", ""]:
            rc, out = self.run_play(node, "drain")
            self.assertNotEqual(rc, 0, node)
            self.assertIn("Set -e maintain_node=", out, node)
        self.assertEqual(self.calls(), [], "a command ran for an invalid node")

    def test_rejects_unknown_action(self):
        rc, out = self.run_play("agent-1", "delete")
        self.assertNotEqual(rc, 0)
        self.assertIn("Set -e maintain_node=", out)
        self.assertEqual(self.calls(), [])


if __name__ == "__main__":
    unittest.main(verbosity=2)
