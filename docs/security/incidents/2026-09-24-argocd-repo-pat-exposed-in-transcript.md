# Credential exposure, 2026-09-24: Argo CD repository PAT printed in an agent transcript

| | |
|---|---|
| What | The GitHub fine-grained PAT held in the operator workstation file `~/.config/veridex/argocd-repo-pat`. It is `ARGOCD_REPO_PAT` in `docs/security/secret-register.yml`, and the password of Argo CD's repository credential Secret `argocd-repo-veridex-platform` |
| Class | PRODUCTION credential. Intended scope: read-only Contents on this one repository. The play's `validate-github-readonly-token.py` check accepted it on 2026-09-25 (it rejects classic PATs and Contents write access) |
| How | Shortly before 00:01Z on 2026-09-25, while preparing the live apply of the Argo CD ordering rule, a Claude Code agent checked the file's format with `head -c 300 <file> \| sed 's/=.*/=<redacted>/'`. The redaction assumed `KEY=value` lines. The file holds the bare token, so the whole token was printed to the session transcript |
| Where exposed | That one session transcript. Not in Git, any log, any evidence file, or the cluster beyond its existing use |
| Potential impact | Anyone with the transcript can read this repository's contents until the token is revoked. The token cannot write (validated as above) |
| Owner decision | 2026-09-24: **keep using the existing PAT**; not rotated. The agent recommended rotation (new PAT, run the play to install it, then revoke the old one) and the owner declined |
| Status | **Open, risk accepted by the owner.** The exposure persists until the token is revoked, or until it expires on 2026-12-14 (per `secret-register.yml`) |
| Prevention | Never print any part of a secret file, even "redacted". To learn its shape, print only non-secret facts (`wc -c`, `grep -c '='`, key names). Better still, source it inside the command that needs it and never echo it. This is the second denylist-redaction exposure (see `2026-09-23-redis-test-credential-exposed-in-transcript.md`) |
| To close | Rotate: create a new fine-grained PAT (this repo, Contents read-only), replace the file, run `ansible/playbooks/bootstrap-argocd.yml` to install it, check that the Argo CD Applications still sync, then revoke the old token on GitHub |
