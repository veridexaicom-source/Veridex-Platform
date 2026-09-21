# Unit 15 steps 2-3 — Redis / repo-server connectivity evidence
Date: 2026-09-20. Cluster: netcup (node set 10.2.1.10/.11/.12/.100/.101).
Method: read-only kubectl for policy/config; breakglass `kubectl exec` into EXISTING pods for probes.
No pod created, no fixture left behind, no cluster state changed. No secret value printed.

## Step 2 — Redis client set (proven, not assumed)
Service argocd-redis: ClusterIP 10.45.178.223, port 6379/TCP only, selector app.kubernetes.io/name=argocd-redis.
EndpointSlice argocd-redis-k2vc5 -> 10.44.3.116 (argocd-redis-c55679569-pdqxv), single endpoint.

Configured clients (REDIS_SERVER + REDIS_PASSWORD from secret argocd-redis/auth):
  argocd-application-controller, argocd-repo-server, argocd-server
Not clients (no redis env at all): applicationset-controller, dex-server, notifications-controller
REDIS_SERVER unset in argocd-cmd-params-cm -> Argo CD default argocd-redis:6379 (in-namespace).

NetworkPolicy argocd-redis-network-policy (Ingress, port 6379) admits exactly:
  argocd-server, argocd-repo-server, argocd-application-controller  (podSelector = same namespace)
=> configured client set and policy allowlist MATCH EXACTLY. No ambiguity. No policy change needed.

NetworkPolicy argocd-repo-server-network-policy (Ingress):
  8081 from argocd-server, application-controller, notifications-controller, applicationset-controller
  8084 from namespaceSelector {} (health/probe port, deliberately broad)
CiliumNetworkPolicy argocd-allow-health-probes opens 8080/8082/8084/9001 only (host, remote-node, health,
  10.44.0.0/16, world). It does NOT open 6379 or 8081.

Enforcement is live (independent evidence): CronJob suite in veridex-policy-test all PASS within 2 min --
  policy-test-denied, policy-test-cross-namespace-denied, policy-test-allowed, policy-test-hubble.

## Step 3 — connectivity proofs
Source validity note: veridex-policy-test is the ONLY namespace with egress default-deny, so its pods are
INVALID negative-test sources (their own egress deny would confound the result). Sources below have
unrestricted egress, so the ingress allowlist is the only possible gate.

ADVERSARIAL (expect BLOCKED):
  applicationset-controller -> argocd-redis:6379    BLOCKED
  dex-server                -> argocd-redis:6379    BLOCKED
  dex-server                -> argocd-repo-server:8081  BLOCKED
CONTROLS (prove the path works, isolating the block to policy):
  dex-server                -> argocd-repo-server:8084  OPEN
  applicationset-controller -> argocd-repo-server:8081  OPEN
POSITIVE, Redis (allowlisted clients):
  repo-server / argocd-server / application-controller -> argocd-redis:6379   all OPEN
POSITIVE, repo-server API 8081 (all four allowlisted callers):
  argocd-server OPEN, application-controller OPEN, notifications-controller OPEN

AUTH ENFORCEMENT (adversarial, from inside redis pod):
  unauthenticated `PING`      -> NOAUTH Authentication required.
  unauthenticated `GET anykey`-> NOAUTH Authentication required.
  authenticated   `PING`      -> PONG      (password read from pod env, never printed)

LIVE AUTHENTICATED CLIENTS (redis CLIENT LIST, mapped by pod IP):
  10.44.4.97  x2  argocd-repo-server
  10.44.4.232 x2  argocd-application-controller
  10.44.3.246 x2  argocd-server
  127.0.0.1   x1  the redis-cli exec used for this check
  => no unexpected client connected.

RUNTIME PERSISTENCE (CONFIG GET, not just args):
  save = "" (empty)   appendonly = no   dir = /data
  /data is empty; no .rdb / .aof present; Deployment declares no volumes; no PVC in argocd namespace.

CONCLUSION: step 3 passes. Redis plaintext cache is memory-only and reachable only by the three
Argo CD components that require it, with authentication enforced.
