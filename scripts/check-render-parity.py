#!/usr/bin/env python3
"""Rule 15b (unit 11 D7): the render-only tasks must match the real k3s config tasks.

    python3 scripts/check-render-parity.py [--repo PATH]

`render-config.yml` in each k3s role holds a copy of the role's real "Write k3s config.yaml" template task
(and, for the server, the `is_first_server` fact). The D7 render job runs the copy, so the copy must not
differ from the real task in any option except dest, owner, group and backup (module options) and name,
register, changed_when, diff and notify (task options). It also fails when:
  (a) the real task sits in a `block:` that carries `vars`, `environment` or `module_defaults`;
  (b) an install playbook sets `vars`, `vars_files`, `vars_prompt`, `environment` or `module_defaults`, or
      passes role parameters, for the k3s roles;
  (c) the `is_first_server` expression in main.yml differs from the one in render-config.yml;
  (d) main.yml or an install playbook includes render-config.yml, or render-config.yml holds any task other
      than the template task and the `is_first_server` fact.

Exit codes: 0 parity holds; 1 a finding; 2 an input could not be read.
"""

import argparse
import pathlib
import sys

import yaml

REPO = pathlib.Path(__file__).resolve().parents[1]
ROLES = {
    "k3s-server": ("Write k3s config.yaml", "k3s_config_file"),
    "k3s-agent": ("Write k3s agent config.yaml", "k3s_agent_config_file"),
}
INSTALL_PLAYBOOKS = ("install-k3s-servers.yml", "install-k3s-agents.yml")
FACT_TASK = "Identify the bootstrap server"
ALLOWED_ARG_DIFFS = frozenset({"dest", "owner", "group", "backup"})
ALLOWED_TASK_DIFFS = frozenset({"name", "register", "changed_when", "diff", "notify"})
CARRIERS = ("vars", "environment", "module_defaults")
PLAY_CARRIERS = ("vars", "vars_files", "vars_prompt", "environment", "module_defaults")
TEMPLATE_MODULES = ("ansible.builtin.template", "template")


class InputError(Exception):
    pass


def load(path: pathlib.Path):
    try:
        return yaml.safe_load(path.read_text(encoding="utf-8"))
    except (OSError, UnicodeError, yaml.YAMLError) as exc:
        raise InputError(f"cannot read {path.name}: {type(exc).__name__}") from exc


def walk(tasks, ancestors=()):
    """Yield (task, ancestor blocks) for every task, descending into block/rescue/always."""
    for task in tasks or []:
        if not isinstance(task, dict):
            continue
        if any(key in task for key in ("block", "rescue", "always")):
            for key in ("block", "rescue", "always"):
                yield from walk(task.get(key), ancestors + (task,))
        else:
            yield task, ancestors


def find(tasks, name):
    return [(task, anc) for task, anc in walk(tasks) if task.get("name") == name]


def module_of(task):
    for key in TEMPLATE_MODULES:
        if key in task:
            return key, task[key]
    return None, None


def check_role(repo: pathlib.Path, role: str, real_name: str, dest_var: str) -> list[str]:
    findings: list[str] = []
    base = repo / "ansible" / "roles" / role / "tasks"
    main = load(base / "main.yml")
    render = load(base / "render-config.yml")
    real = find(main, real_name)
    if len(real) != 1:
        return [f"15b: {role} main.yml has {len(real)} tasks named {real_name!r}, expected one"]
    real_task, ancestors = real[0]
    for block in ancestors:
        for key in CARRIERS:
            if key in block:
                findings.append(f"15b(a): the real {role} config task sits in a block that sets `{key}`")
    copies = find(render, real_name)
    if len(copies) != 1:
        return findings + [f"15b: {role} render-config.yml has {len(copies)} tasks named {real_name!r}, expected one"]
    copy, copy_ancestors = copies[0]
    if copy_ancestors:
        findings.append(f"15b: the {role} render task must not sit inside a block")

    real_module, real_args = module_of(real_task)
    copy_module, copy_args = module_of(copy)
    if real_module is None or copy_module is None:
        return findings + [f"15b: {role}: the config task is not a template task"]
    if real_module != copy_module:
        findings.append(f"15b: {role}: the render task uses a different module")
    if not isinstance(real_args, dict) or not isinstance(copy_args, dict):
        return findings + [f"15b: {role}: template options are not a mapping"]
    for key in sorted(set(real_args) | set(copy_args)):
        if key in ALLOWED_ARG_DIFFS:
            continue
        if real_args.get(key, "<absent>") != copy_args.get(key, "<absent>"):
            findings.append(f"15b: {role}: template option `{key}` differs between main.yml and render-config.yml")
    expected_dest = "{{ k3s_render_dest | default(" + dest_var + ") }}"
    if real_args.get("dest") != "{{ " + dest_var + " }}":
        findings.append(f"15b: {role}: the real task's dest is not `{{{{ {dest_var} }}}}`")
    if copy_args.get("dest") != expected_dest:
        findings.append(f"15b: {role}: the render task's dest is not the render override of `{dest_var}`")
    for key in sorted(set(real_task) | set(copy)):
        if key in ALLOWED_TASK_DIFFS or key in TEMPLATE_MODULES:
            continue
        if real_task.get(key, "<absent>") != copy.get(key, "<absent>"):
            findings.append(f"15b: {role}: task option `{key}` differs between main.yml and render-config.yml")

    # (c) the bootstrap-server fact, and (d) nothing else in the render file
    allowed_names = {real_name} | ({FACT_TASK} if role == "k3s-server" else set())
    rendered_tasks = [task for task, _ in walk(render)]
    for task in rendered_tasks:
        if task.get("name") not in allowed_names:
            findings.append(f"15b(d): {role} render-config.yml holds a task other than the reviewed ones")
    if role == "k3s-server":
        real_fact, copy_fact = find(main, FACT_TASK), find(render, FACT_TASK)
        if len(real_fact) != 1 or len(copy_fact) != 1:
            findings.append("15b(c): the `is_first_server` fact task is missing or repeated")
        else:
            real_set = real_fact[0][0].get("ansible.builtin.set_fact", real_fact[0][0].get("set_fact"))
            copy_set = copy_fact[0][0].get("ansible.builtin.set_fact", copy_fact[0][0].get("set_fact"))
            if real_set != copy_set or not isinstance(real_set, dict) or set(real_set) != {"is_first_server"}:
                findings.append("15b(c): the `is_first_server` expression differs between main.yml and render-config.yml")
    return findings


def check_playbooks(repo: pathlib.Path) -> list[str]:
    findings: list[str] = []
    for name in INSTALL_PLAYBOOKS:
        plays = load(repo / "ansible" / "playbooks" / name)
        for play in plays or []:
            for key in PLAY_CARRIERS:
                if key in play:
                    findings.append(f"15b(b): {name} sets `{key}` for the k3s roles")
            for entry in play.get("roles", []) or []:
                if not isinstance(entry, str):
                    findings.append(f"15b(b): {name} passes role parameters or options to a role")
            for section in ("pre_tasks", "tasks", "post_tasks"):
                for task, _ in walk(play.get(section)):
                    if "render-config" in str(task):
                        findings.append(f"15b(d): {name} includes render-config")
    return findings


def check_includes(repo: pathlib.Path) -> list[str]:
    findings: list[str] = []
    roles = repo / "ansible" / "roles"
    for path in sorted(roles.rglob("*.yml")):
        if path.name == "render-config.yml":
            continue
        if "render-config" in path.read_text(encoding="utf-8", errors="replace"):
            findings.append(f"15b(d): {path.relative_to(repo).as_posix()} refers to render-config")
    return findings


def check(repo: pathlib.Path) -> list[str]:
    findings: list[str] = []
    for role, (real_name, dest_var) in ROLES.items():
        findings += check_role(repo, role, real_name, dest_var)
    return findings + check_playbooks(repo) + check_includes(repo)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--repo", type=pathlib.Path, default=REPO)
    args = parser.parse_args(argv)
    try:
        findings = check(args.repo.resolve())
    except InputError as exc:
        print(f"INPUT ERROR: {exc}", file=sys.stderr)
        return 2
    for finding in findings:
        print(f"FAIL: {finding}")
    print(f"render parity: {'FAIL' if findings else 'PASS'}" + (f" ({len(findings)} finding(s))" if findings else ""))
    return 1 if findings else 0


if __name__ == "__main__":
    sys.exit(main())
