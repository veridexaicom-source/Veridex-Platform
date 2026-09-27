"""Usage: python test_capture_verdicts.py capture-gate22-readonly.sh <runtime dir>

Attacks capture-gate22-readonly.sh's verdicts with the Tier 2 reviewers'
scenarios. Each case runs through the script's REAL emit() function, loaded
from the script: a fixture holding the case's output (raw bytes, CRLF kept)
is the captured command, and the verdict comes from the evidence file emit()
writes. So capture, CR stripping, exit status, the grep()/none() wrapper and
the evidence writer are all exercised, not copies of them. Every check has
its real output (must PASS) and at least one broken variant (must FAIL)."""
import os, re, shlex, subprocess, sys, tempfile

script, runtime = sys.argv[1], sys.argv[2]
text = open(script, encoding="utf-8").read()
emit_fn = re.search(r"^emit\(\) \{\n.*?^\}\n", text, re.S | re.M).group(0)
code = "\n".join(l for l in text.splitlines() if not l.lstrip().startswith("#"))
assert "! grep" not in code, "negations must use none(): '! grep' passes on a grep error"
BASH = os.environ.get("GIT_BASH", "C:/Program Files/Git/bin/bash.exe")  # not WSL's bash


def verdict(check):
    # The emit call spans lines joined by "\\\n"; the verdict is argument 5.
    m = re.search(r"^emit " + check + r" .*?(?=^\s*$|^emit )", text, re.S | re.M)
    v = shlex.split(m.group(0).replace("\\\n", " "))[5]
    assert v.strip(), check + " has an empty verdict, which always passes"
    return v


def body(name):
    # The body follows "limitations:", a blank line, the title and a blank
    # line. The command field can span several lines, so no fixed offset.
    lines = open(os.path.join(runtime, name), encoding="utf-8", newline="").read().split("\n")
    i = next(n for n, l in enumerate(lines) if l.startswith("limitations: "))
    return "\n".join(lines[i + 4:])


def run(v, out, shape="{cat}"):
    with tempfile.TemporaryDirectory() as d:
        fixture = os.path.join(d, "fixture").replace("\\", "/")
        with open(fixture, "wb") as f:
            f.write(out.encode("utf-8"))
        # shape places the fixture's cat inside a failing command line.
        cmd = shape.format(cat="cat " + shlex.quote(fixture))
        driver = "\n".join([
            "set -uo pipefail",
            "OUT=" + shlex.quote(d.replace("\\", "/")) + " REPO=r PC=p PS=s",
            emit_fn,
            "emit G99-C1 id lim title " + shlex.quote(v) + " " + shlex.quote(cmd) + " >/dev/null",
        ])
        subprocess.run([BASH, "-c", driver], stderr=subprocess.DEVNULL, check=False)
        ev = open(os.path.join(d, "g99-c1.txt"), encoding="utf-8", newline="").read()
        assert "\r" not in ev, "emit() saved an evidence file containing CR"
        return re.search(r"^result: (\w+)$", ev, re.M).group(1)


c = {n: verdict("G22-C" + str(n)) for n in (1, 3, 4, 5, 8, 9, 10, 11)}
b = {n: body("g22-c%d.txt" % n) for n in c}
crlf = lambda s: s.replace("\n", "\r\n")
cases = [
    ("C1 real output", c[1], b[1], "PASS"),
    ("C1 real output, CRLF", c[1], crlf(b[1]), "PASS"),
    ("C1 body excludes header", "none -q 'exit_status:'", b[1], "PASS"),
    ("C1 forbidden + scanned 0", c[1], "Error from server (Forbidden): pods is forbidden\nscanned 0 workload objects", "FAIL"),
    ("C1 forbidden, scanned 214", c[1], "Error from server (Forbidden): x\nStatefulSet/veridex-object/minio minio MINIO_KMS_SECRET_KEY secretKeyRef=minio-kms-key\nscanned 214 workload objects", "FAIL"),
    ("C1 literal key present", c[1], "StatefulSet/veridex-object/minio minio MINIO_KMS_SECRET_KEY secretKeyRef=minio-kms-key\nPod/x/y c MINIO_KMS_SECRET_KEY LITERAL\nscanned 214 workload objects", "FAIL"),
    ("C1 scanned 5, no minio ref", c[1], "scanned 5 workload objects", "FAIL"),
    ("C1 last statement fails", c[1], b[1], "FAIL", "{cat}; exit 1"),
    ("C1 pipe head fails", c[1], b[1], "FAIL", "false | {cat}"),
    ("C1 earlier statement fails", c[1], b[1], "FAIL", "false; {cat}"),
    ("C3 real output", c[3], b[3], "PASS"),
    ("C3 C2 FAIL, 2 buckets", c[3], "result: FAIL\nobject versions inventoried: 10\n  a: 5 plaintext, 0 under veridex-object-key-1, 0 other\n  b: 2 plaintext, 0 under veridex-object-key-1, 3 other", "FAIL"),
    ("C3 C2 FAIL, all buckets 0 other", c[3], "result: FAIL\nobject versions inventoried: 10\n  a: 5 plaintext, 5 under veridex-object-key-1, 0 other", "FAIL"),
    ("C3 PASS header, 3 other", c[3], "result: PASS\nobject versions inventoried: 10\n  b: 2 plaintext, 0 under veridex-object-key-1, 3 other", "FAIL"),
    ("C3 CRLF, 3 other", c[3], crlf("result: PASS\nobject versions inventoried: 10\n  b: 2 plaintext, 0 under veridex-object-key-1, 3 other\n"), "FAIL"),
    ("C4 real output", c[4], b[4], "PASS"),
    ("C4 sts OutOfSync", c[4], b[4].replace("StatefulSet/minio Synced", "StatefulSet/minio OutOfSync"), "FAIL"),
    ("C4 app Degraded", c[4], b[4].replace("Synced Healthy", "Synced Degraded", 1), "FAIL"),
    ("C5 real output", c[5], b[5], "PASS"),
    ("C5 real output, CRLF", c[5], crlf(b[5]), "PASS"),
    ("C5 auto-encryption off", c[5], b[5].replace("AUTO_ENCRYPTION=on", "AUTO_ENCRYPTION=off"), "FAIL"),
    ("C5 3 of 4 ready", c[5], b[5].replace("ready=4", "ready=3"), "FAIL"),
    ("C8 real output", c[8], b[8], "PASS"),
    ("C8 one literal key", c[8], b[8].replace("in tree: 0", "in tree: 1"), "FAIL"),
    ("C8 ten literal keys", c[8], b[8].replace("in tree: 0", "in tree: 10"), "FAIL"),
    ("C9 real output", c[9], b[9], "PASS"),
    ("C9 history hit", c[9], b[9].replace("all refs: 0", "all refs: 2"), "FAIL"),
    ("C9 no decision", c[9], b[9].replace("Decided: no purge", "Undecided"), "FAIL"),
    ("C10 real output", c[10], b[10], "PASS"),
    ("C10 plaintext password", c[10], b[10].replace("rootPassword: ENC[", "rootPassword: hunter2"), "FAIL"),
    ("C10 literal in history", c[10], b[10].replace("all refs: 0", "all refs: 1"), "FAIL"),
    ("C11 real output", c[11], b[11], "PASS"),
    ("C11 record missing", c[11], "", "FAIL"),
    ("none() on grep error", "none -qE '(' ", "anything", "FAIL"),
]
bad = 0
for name, v, out, want, *shape in cases:
    got = run(v, out, *shape)
    bad += got != want
    print(f"{'ok ' if got == want else 'BAD'} {name:32} got {got}, want {want}")
print(f"{len(cases) - bad}/{len(cases)} as expected")
sys.exit(bad)
