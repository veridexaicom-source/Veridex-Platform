# Credential exposure, 2026-09-23: Redis gate14 test password printed in an agent transcript

| | |
|---|---|
| What | The plaintext password of the Redis cache's `gate14` ACL user, key `gate14-password` of Secret `redis-cache-users` (`kubernetes/platform/cache/redis/redis-cache-users.enc.yaml`) |
| Class | NON-PRODUCTION, test-only credential under ordering decision O10 (label `veridex.io/credential-class=test-only-O10`) |
| How | During the Gate 14 build, a Claude Code agent decrypted the file in memory to verify the ACL's structure (default user off, password stored as a hash, `-@dangerous`). Its redaction masked the ACL line's hash but not the separate `gate14-password` key, whose value was printed to the session transcript |
| Where exposed | That one session transcript. Not in Git (the file stays SOPS-encrypted), not in any log or evidence file, not on the cluster |
| Live impact | None. Redis had never been deployed, so the value protected nothing live and was never loaded into a running Redis |
| Response | Rotated before first deployment, in the same session: a new value from `secrets.token_urlsafe(32)` generated in memory, its SHA-256 written to the `gate14` ACL line, the file re-encrypted to both age recipients. Verified without printing any value: the ACL hash matches the new password, the exposed value is no longer valid anywhere in the file, `user default off` is unchanged, and the Secret's name, namespace and label are preserved |
| Why this closes it | The exposed value was never deployed and has been replaced before the first deployment, so it can never authenticate to any Redis this repository creates |
| Prevention | When inspecting a decrypted Secret, print key names and structural tokens only, and redact every value by default rather than pattern-matching the known ones. The mistake was a denylist redaction where an allowlist was needed |
| Register | `docs/security/secret-register.yml` entry updated to record the rotation |
