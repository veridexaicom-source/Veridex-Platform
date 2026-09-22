# Break-glass kubeconfig use, 2026-09-22: G14-B9 server-side dry runs

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | Claude Code agent, on the repository owner's explicit written authorization in session (2026-09-22), which fixed the identity, the four namespaces, one minimal NetworkPolicy each, `--dry-run=server` on every submission, the prechecks, the before/after counts and the stop conditions |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml`, identity `system:admin`. The file's contents were not printed or copied |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, confirmed through this kubeconfig before use |
| Window | 2026-09-22T17:30:57Z to 17:31:13Z (16 seconds) |
| Why | G14-B9's remaining portion: prove the live O10 guard denies a NetworkPolicy in each covered namespace. The check needs create permission; the default identity is read-only |
| Commands | `get namespace kube-system -o jsonpath={.metadata.uid}`; `auth whoami`; then, for each of `cnpg-system`, `veridex-database`, `veridex-messaging`, `veridex-derived`: `-n <ns> create -f - --dry-run=server` with a minimal NetworkPolicy (`podSelector: {}`, `policyTypes: [Ingress]`) |
| What changed | **Nothing.** Every submission was a server-side dry run and every one was refused by admission. NetworkPolicy counts in the four namespaces were 0 before and 0 after, read with the default read-only identity. No apply, create without dry-run, patch, delete or other mutation was issued |
| Result | All four denied by `veridex-o10-deny-namespaced-network-policy`, each carrying that policy's own message. G14-B9 PASS: `docs/evidence/gates/gate-14/b9-2026-09-22.md` |
| Stop conditions | None triggered |
| Emergency mutation? | No. Nothing was mutated, so §4's expiry and zero-drift requirements do not apply |
