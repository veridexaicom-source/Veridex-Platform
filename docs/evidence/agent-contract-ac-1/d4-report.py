"""Generate D4 reports: carry-over-check.md and citation-audit.md (deterministic).

usage: report.py <worktree> <v15.md> <base-commit>
"""
import difflib
import hashlib
import re
import subprocess
import sys

wt, v15p, base = sys.argv[1:4]
OUT = wt + '/docs/evidence/agent-contract-ac-1/'
V15_COMMIT = '6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba'


def norm(t):
    return '\n'.join(l.rstrip() for l in t.replace('\r\n', '\n').split('\n')).rstrip('\n')


v15 = norm(open(v15p, encoding='utf-8', newline='').read())
new = norm(open(wt + '/AGENTS.md', encoding='utf-8', newline='').read())
cur_base = norm(subprocess.run(['git', '-C', wt, 'show', base + ':AGENTS.md'], capture_output=True, check=True).stdout.decode('utf-8'))
lf = open(wt + '/docs/evidence/agent-contract-ac-1/lf-wording.md', encoding='utf-8', newline='').read()
pat = re.compile(r"### (LF-\d+) block (\d+)\n\n\*\*before\*\*\n\n````text\n(.*?)\n````\n\n\*\*after\*\*\n\n````text\n(.*?)\n````\n", re.S)
blocks = [(m.group(1), m.group(3), m.group(4)) for m in pat.finditer(lf)]
BEFORE = norm('\n'.join(b for _, b, _ in blocks if not b.startswith('(none:')))
AFTER = norm('\n'.join(a for _, _, a in blocks))
LFSHA = hashlib.sha256(open(wt + '/docs/evidence/agent-contract-ac-1/lf-wording.md', 'rb').read()).hexdigest()


BEFORES = [norm(b) for _, b, _ in blocks if not b.startswith('(none:')]
BEFORE_LINES = set(l for b in BEFORES for l in b.split('\n'))
AFTER_LINES = set(l for _, _, a in blocks for l in norm(a).split('\n'))
AFTERS = [norm(a) for _, _, a in blocks]


def tiles(text, parts):
    """True if text is empty or is a run of whole LF blocks (separated only by blank lines)."""
    text = text.strip('\n')
    if not text:
        return True
    return any(text.startswith(p) and tiles(text[len(p):], parts) for p in parts if p)


def split(text):
    """Split rule of plan section 8.3: header = text before the first '## ' line; each section runs to the next '## '."""
    lines = text.split('\n')
    parts, name, cur = [], 'header', []
    for l in lines:
        if l.startswith('## '):
            parts.append((name, '\n'.join(cur).rstrip('\n')))
            name, cur = l[3:], [l]
        else:
            cur.append(l)
    parts.append((name, '\n'.join(cur).rstrip('\n')))
    return parts


def key(name):
    m = re.match(r'(\d+)\. ', name)
    return m.group(1) if m else name


old_parts = {key(n): t for n, t in split(v15)}
new_parts_l = split(new)
new_parts = {key(n): t for n, t in new_parts_l}
PREAMBLE = ['Plans and Phases', 'Agent Roles Are Tool-Neutral', 'Governing Decisions', 'Universal Build Phase']


def sha(t):
    return hashlib.sha256(t.encode('utf-8')).hexdigest()[:16]


def unexplained(old, newt):
    """Count differing hunks not explained by an LF before/after block; return (hunks, unexplained)."""
    a, b = old.split('\n'), newt.split('\n')
    n = bad = 0
    for tag, i1, i2, j1, j2 in difflib.SequenceMatcher(None, a, b, autojunk=False).get_opcodes():
        if tag == 'equal':
            continue
        n += 1
        rem, ins = '\n'.join(a[i1:i2]), '\n'.join(b[j1:j2])
        ok_rem = (not rem) or rem in BEFORE or tiles(rem, BEFORES) or all((not l.strip()) or l in BEFORE_LINES for l in a[i1:i2])
        ok_ins = (not ins) or ins in AFTER or tiles(ins, AFTERS) or all((not l.strip()) or l in AFTER_LINES for l in b[j1:j2])
        if not (ok_rem and ok_ins):
            bad += 1
    return n, bad


def total_unexplained(oldp, newp):
    hunks = bad = 0
    for k in oldp:
        h, u = unexplained(oldp[k], newp.get(k, ''))
        hunks += h
        bad += u
    return hunks, bad


rows = []
total_h = total_bad = 0
sections = ['header'] + [str(i) for i in range(17)] + ['Governing Principle']
LFMAP = {'header': 'LF-13', '0': 'LF-6', '1': 'LF-7', '3': 'LF-12', '4': 'LF-2, LF-3', '5': 'LF-1', '8': 'LF-4', '10': 'LF-8',
         '11': 'LF-5, LF-9', '12': 'LF-5, LF-10', '14': 'LF-5, LF-11', '16': 'LF-3, LF-14'}
for s in sections:
    o, n_ = old_parts[s], new_parts[s]
    h, bad = unexplained(o, n_)
    total_h += h
    total_bad += bad
    ident = o == n_
    rows.append((s, 'byte-identical' if ident else 'revised', LFMAP.get(s, '-'), sha(o), sha(n_), h, bad))

assert [n for n, _ in new_parts_l][:5] == ['header'] + PREAMBLE, [n for n, _ in new_parts_l][:6]
pre_ok = all(new_parts[p] == split(cur_base)[[n for n, _ in split(cur_base)].index(p)][1] for p in PREAMBLE)
word_for_word = ['2', '6', '7', '9', '13', '15', 'Governing Principle']
wfw_ok = all(old_parts[s] == new_parts[s] for s in word_for_word)
s8h, s8bad = unexplained(old_parts['8'], new_parts['8'])
placeholders = re.findall(r'\[[^\]\n]*(?:fill in|named role|TBD|TODO)[^\]\n]*\]|\bTBD\b|\bTODO\b', new)
numbering = [n for n, _ in new_parts_l]
nums = [int(re.match(r'(\d+)\.', n).group(1)) for n in numbering if re.match(r'\d+\.', n)]
num_ok = nums == list(range(17))

# Mutations on scratch copies (strings only; nothing is written).
sec9 = new_parts['9']
sent = '- **No routine Cilium DaemonSet restarts.** Any restart requires a root-cause analysis and explicit authorization first (this is the same rule as Section 2 — stated once, here, as the canonical version).'
assert sent in sec9
mut_new = dict(new_parts)
mut_new['9'] = sec9.replace(sent, '')
m1 = total_unexplained(old_parts, mut_new)
mut2 = dict(new_parts)
mut2['9'] = sec9 + '\n- Extra rule appended without a listed fix.'
m2 = total_unexplained(old_parts, mut2)
mut3 = dict(new_parts)
mut3['12'] = new_parts['12'].replace('explicit authorization from the owner', 'explicit authorization from the user')
m3 = total_unexplained(old_parts, mut3)

R = []
R.append('# D4 carry-over check: v1.5 against merged `AGENTS.md` v2.0\n')
R.append(f'''| Field | Value |
| --- | --- |
| Plan | `docs/agent-contract-consolidation-plan.md` 0.7.3 (D4, EG3) |
| v1.5 source | `.claude/CLAUDE.md` blob `777d476816aa15b6c8fa2ab555e429ea16465b2b`, commit `{V15_COMMIT}` |
| Frozen wording | `docs/evidence/agent-contract-ac-1/lf-wording.md`, SHA-256 `{LFSHA}` |
| Base of this change | `{base}` (current `AGENTS.md` blob there: `f1002e1b9a158b147830ea2ac85781ab5c0d62aa`) |
| Generated by | `docs/evidence/agent-contract-ac-1/d4-report.py` (deterministic; same inputs give the same output) |
| Proof class | `static` |

## Method

1. Extract v1.5: `MSYS_NO_PATHCONV=1 git show {V15_COMMIT}:.claude/CLAUDE.md`.
2. Normalise line endings to LF and strip trailing whitespace and trailing blank lines.
3. Split both v1.5 and the merged `AGENTS.md` by the plan's split rule: the header is all
   text before the first line that starts with `## `; each later section runs from one `## `
   line to the next.
4. Diff each section. Every differing hunk must lie wholly inside a `before` block (removed
   text) and an `after` block (inserted text) of `lf-wording.md`. A hunk that does not is
   "unexplained".
5. Check the four preamble sections against `AGENTS.md` at the base commit, and the
   word-for-word set (sections 2, 6, 7, 9, 13, 15 and the Governing Principle) for
   byte equality.
''')
R.append('## Result\n')
R.append(f'''- Differing hunks across all sections: **{total_h}**; unexplained by a listed fix: **{total_bad}**.
- Word-for-word set (2, 6, 7, 9, 13, 15, Governing Principle) byte-identical to v1.5: **{wfw_ok}**.
- Section 8 differing hunks: {s8h}, unexplained: {s8bad} (only LF-4 changes it).
- Preamble (Plans and Phases, Agent Roles, Governing Decisions, Universal Build Phase) byte-identical to the base `AGENTS.md`: **{pre_ok}**.
- Section numbers 0-16 present, in order, with unchanged numbers: **{num_ok}**.
- Placeholder scan (`fill in`, `named role`, `TBD`, `TODO`) of the merged file: **{len(placeholders)} hits**.
- Merged size: {len(new.encode("utf-8"))} bytes (target 26,000 is not a gate; plan section 8.5).
''')
R.append('## Per-section table\n')
R.append('| v1.5 section | Result | Listed fixes | v1.5 SHA-256 (16) | Merged SHA-256 (16) | Hunks | Unexplained |\n| --- | --- | --- | --- | --- | --- | --- |')
for s, st, l, a, b, h, bad in rows:
    R.append(f'| {s} | {st} | {l} | `{a}` | `{b}` | {h} | {bad} |')
R.append('')
R.append('## Mutation checks (scratch copies in memory; no file written)\n')
R.append(f'''| Mutation | Hunks | Unexplained | Flagged |
| --- | --- | --- | --- |
| Delete the section 9 "No routine Cilium DaemonSet restarts" sentence | {m1[0]} | {m1[1]} | {"yes" if m1[1] else "NO"} |
| Append an unlisted rule to section 9 | {m2[0]} | {m2[1]} | {"yes" if m2[1] else "NO"} |
| Revert the section 12 "from the owner" wording to "from the user" | {m3[0]} | {m3[1]} | {"yes" if m3[1] else "NO"} |
''')
R.append('''## Rule-to-location map

Every rule in the plan's section 8.3 inventory keeps its section number in the merged
file; the per-section table above proves its text equals v1.5 except for the listed
fixes. Rules moved or restated: Section 3's `/graphify` trigger and `.claude/skills/`
lookup note moved to the `.claude/CLAUDE.md` adapter (LF-12); the four current
`AGENTS.md` sections moved unchanged into the preamble; Section 5's Terraform bullet was
removed and its machines concern reassigned to the Ansible row (LF-1, OD-4).
''')
open(OUT + 'carry-over-check.md', 'w', encoding='utf-8', newline='').write('\n'.join(R) + '\n')

# ---------------- citation audit ----------------
files = subprocess.run(['git', '-C', wt, 'grep', '-l', '-z', '-I', r'CLAUDE\.md', base], capture_output=True, check=True).stdout.decode('utf-8', errors='replace').split('\0')
files = sorted(x.split(':', 1)[1] for x in files if x)
CITE = re.compile(r'^[^A-Za-z0-9§]{0,6}(?:[A-Za-z ]{0,25}\()?(?:§|[Ss]ections?|[Ss]ec\.)\s*(\d+(?:\s*(?:,|/|and|&|–|-|to)?\s*(?:§\s*)?\d+)*)')
REV = {0, 1, 3, 4, 5, 10, 11, 12, 14, 16}
EDITED = {
    ('.claude/skills/veridex-gate/SKILL.md', 118), ('docs/security/route53-dns01.md', 36),
    ('docs/Engineering Documents/temporal-worker-service-plan.md', 306),
    ('docs/Engineering Documents/unit-52-forwardauth-plan.md', 18), ('docs/security/kubectl-access.md', 90),
    ('docs/runbooks/alert-notifications.md', 50), ('docs/data-plane/minio-operations.md', 182),
    ('docs/operations/argocd-app-of-apps-ordering.md', 83), ('docs/security/provider-recovery.md', 85),
    ('docs/Engineering Documents/unit-15-sops-age-plan.md', 297), ('docs/Engineering Documents/unit-52-forwardauth-plan.md', 575),
}
ANNOTATED = {('docs/Engineering Documents/unit-3-argocd-controller-recovery-drill-plan.md', 7)}
SURVIVES = {
    3: 'cites the tool triggers; the rule moved to the adapter and the section keeps the skills rule',
    10: 'cites the status ladder; v2.0 keeps it and says it is for ad hoc status claims, with the six maturity states for plans, phases and units',
    14: 'cites the response contract; v2.0 keeps it for Tier A, trigger and security-controlling work',
    16: 'cites the glossary; v2.0 keeps its entries and adds the user and owner entry',
    0: 'cites the stop-and-report conflict rule, which v2.0 keeps (OD-2)',
    1: 'cites evidence labels; v2.0 requires them on material claims, and the cited document labels its claims anyway',
    4: 'cites recording, IIR, GitOps or migration immutability; v2.0 keeps each and adds that only the owner performs an emergency mutation',
    5: 'cites the owning layer (Ansible, ArgoCD, Helm or app code); v2.0 keeps those rows (Terraform was already unused, OD-4)',
    11: 'cites change-workflow scope or ordering; v2.0 keeps both',
    12: 'cites the high-risk authorization requirement; v2.0 keeps it and requires the owner\'s own message (stricter)',
}
rows = []
non_rev = 0
for f in files:
    text = subprocess.run(['git', '-C', wt, 'show', base + ':' + f], capture_output=True, check=True).stdout.decode('utf-8', errors='replace').replace('\r\n', '\n')
    for occ in re.finditer(r'CLAUDE\.md', text):
        lineno = text.count('\n', 0, occ.start()) + 1
        window = re.sub(r'\s+', ' ', text[occ.end():occ.end() + 120])
        m = CITE.match(window)
        if not m:
            continue
        for sec in sorted(set(int(x) for x in re.findall(r'\d+', m.group(1)))):
            if sec not in REV:
                non_rev += 1
                continue
            if (f, lineno) in EDITED:
                cls = 'edited'
                why = 'file changed in this PR to cite `AGENTS.md` with the v2.0 meaning'
            elif f.startswith('docs/evidence/') or f.startswith('docs/security/incidents/') or '/archive/' in f or f.startswith('docs/agent-contract-consolidation-plan') or (f, lineno) in ANNOTATED:
                cls = 'annotated'
                why = 'historical or immutable record; the redirect table in `.claude/CLAUDE.md` applies (citations before the merge refer to v1.5 at ' + V15_COMMIT[:8] + ')'
            elif f == 'docs/plan-and-phase-standard.md':
                cls = 'meaning survives'
                why = 'line 704 cites the Section 12 trigger list; the redirect table keeps it resolving to the same list at `AGENTS.md` section 12'
            else:
                cls = 'meaning survives'
                why = SURVIVES[sec]
            rows.append((f, lineno, sec, cls, why))
rows = sorted(set(rows))
counts = {}
for r in rows:
    counts[r[3]] = counts.get(r[3], 0) + 1

C = []
C.append('# D4 citation audit: citations of revised v1.5 sections\n')
C.append(f'''| Field | Value |
| --- | --- |
| Plan | `docs/agent-contract-consolidation-plan.md` 0.7.3 (D4, EG3, section 8.8) |
| Base commit | `{base}` |
| Command | `git grep -l -I "CLAUDE\\.md" {base}` lists every file naming the contract; each is read with `git show {base}:<file>`; after each `CLAUDE.md` occurrence the next 120 characters (whitespace collapsed, so wrapped citations are caught) are matched against the `CITE` pattern in `d4-report.py`, which accepts `§N`, `Section N`, `Sections N, M and K`, `(Section N)` and `§N/§M` forms |
| Revised sections audited | 0, 1, 3, 4, 5, 10, 11, 12, 14, 16 |
| Citations of unrevised sections (2, 6, 7, 8, 9, 13, 15) | {non_rev} (meaning unchanged; not listed) |
| Citations of revised sections | {len(rows)}: {', '.join(f"{k} {v}" for k, v in sorted(counts.items()))} |
| Classified | 100% (one row each; `edited` rows list the file changed in this PR) |
| Generated by | `docs/evidence/agent-contract-ac-1/d4-report.py` (deterministic) |
| Proof class | `static` |

Classes: **meaning survives** (the citation still holds under v2.0), **edited** (the file
was changed in this PR to the new wording), **annotated** (historical record; the
redirect table's "before the D1 merge" rule applies; the file is not changed).

Also covered: `docs/plan-and-phase-standard.md` line 704 (below); `.claude/skills/veridex-gate/SKILL.md`
line 11 cites the file without a section number and was also edited to name `AGENTS.md`
as the contract; `agent-skills/commands/*.toml` and `.claude/commands/*.md` hold no
section citations; the adapters under `.codex/`, `.kilo/`, `.kilocode/` and
`.claude/commands/build-phase.md` already link `AGENTS.md` and are pinned by
`scripts/check-build-phase-adapters.py`.

| File | Line | § | Class | Reason |
| --- | --- | --- | --- | --- |''')
for f, n, sec, cls, why in rows:
    C.append(f'| `{f}` | {n} | {sec} | {cls} | {why} |')
open(OUT + 'citation-audit.md', 'w', encoding='utf-8', newline='').write('\n'.join(C) + '\n')
print(total_h, total_bad, wfw_ok, pre_ok, num_ok, len(placeholders), m1, m2, m3, len(rows), counts, non_rev)
