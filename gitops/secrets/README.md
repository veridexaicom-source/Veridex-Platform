# Secrets placeholder

The repository has not yet selected between the competing SOPS + age and Sealed Secrets approaches. That decision, including its interaction with Longhorn, must be closed before Gates 13 and 24.

Until then, [`docs/security/secret-register.yml`](../../docs/security/secret-register.yml) is the source of truth for which secrets exist and where they are held. Do not commit secret values or add a controller manifest here before the mechanism is approved.
