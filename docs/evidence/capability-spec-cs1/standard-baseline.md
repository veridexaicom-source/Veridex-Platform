# Standard baseline for CAPABILITY-SPEC-METHOD-PLAN (CS-1a)

Required by `CAPABILITY-SPEC-METHOD-PLAN` revision 2.3.2, Section 2, before D1
starts. It fixes the text of standard 5.0.0 Sections 2, 3, 4 and 9 that the
method (D1) was written against. If the meaning of any of these sections
changes before D8 merges, the D1 and D7 reviews repeat. An editorial change
does not trigger a repeat.

| Field | Value |
| --- | --- |
| Plan and revision | `CAPABILITY-SPEC-METHOD-PLAN` 2.3.2, commit `272cec4fa403e165dff04ed440809deee10f7184` (approved for D1 and D2 by ledger row O101) |
| `main` commit | `cdf956d0326d241d8f1f41112a49ab471259993e` |
| Standard | `docs/plan-and-phase-standard.md`, `VERIDEX-PLAN-STANDARD` 5.0.0 |
| Standard blob | `8169dcdade9ced443df1def69cd6fd0541961706` (the same blob as at `3896a528`, where the plan's claims were inspected) |
| Captured by | Builder (Claude Code, Opus 5.5), 2026-10-21 |
| Proof class | `static` |

## Section hashes

Each section runs from its numbered level-2 heading line up to, but not
including, the next level-2 heading line. The text is UTF-8 with LF line
endings, ending in one LF.

| Section | Heading line | Lines in the blob | SHA-256 |
| --- | --- | --- | --- |
| 2 | `## 2. One-unit lifecycle` | 50-81 | `c8463b330bba4e4de66f2953adddebb76a94e57ac2dfc188245407bdffb26038` |
| 3 | `## 3. Deliverables and identifiers` | 82-122 | `414a41326a9f7563c561edcbe98e2146229ddc1684875d866e44fae0c9c51236` |
| 4 | `## 4. Capability maturity` | 123-146 | `16c8d4db00c7e3d5d426e89f68a35dd0a346959dc7d4413547513c8228a66b23` |
| 9 | `## 9. Closure` | 298-317 | `d48b64b9e3399757add77eb25dc16dc6ca7d2a5339a3e427213bcf39bfbc0c79` |

## How to reproduce

Run from a clean checkout. The script reads the blob, so the working tree's
line endings do not matter.

```sh
git show 8169dcdade9ced443df1def69cd6fd0541961706 | python3 -I -c '
import hashlib, re, sys
lines = sys.stdin.buffer.read().decode("utf-8").split("\n")
heads = [i for i, l in enumerate(lines) if l.startswith("## ")]
for n in ("2", "3", "4", "9"):
    i = next(k for k in heads if re.match(r"## " + n + r"\. ", lines[k]))
    j = next((k for k in heads if k > i), len(lines))
    text = "\n".join(lines[i:j]) + "\n"
    print(n, hashlib.sha256(text.encode("utf-8")).hexdigest())
'
```

Result on 2026-10-21: the four hashes above.

## Limits

- A hash shows that the bytes changed, not whether the meaning changed. When a
  hash differs, a reviewer decides whether the change is editorial or one of
  meaning, and records that decision.
- D8's own pointer in the standard is exempt (plan Section 2).
