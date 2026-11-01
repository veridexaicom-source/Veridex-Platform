#!/usr/bin/env bash
set -euo pipefail

output=${GITHUB_OUTPUT:-/dev/stdout}
keys=(all site plan namespace monitoring argocd vm_route rbac yaml ansible minio object declared auth spread forwardauth outbox verification)
for key in "${keys[@]}"; do printf '%s=false\n' "$key" >> "$output"; done

if [[ ${EVENT_NAME:-} == workflow_dispatch ]]; then
  for key in "${keys[@]}"; do printf '%s=true\n' "$key" >> "$output"; done
  exit 0
fi

base=${BEFORE:-}
[[ ${EVENT_NAME:-} == pull_request ]] && base=${PR_BASE:-}
if [[ -z "$base" || "$base" =~ ^0+$ ]] || ! git cat-file -e "$base^{commit}" 2>/dev/null; then
  for key in "${keys[@]}"; do printf '%s=true\n' "$key" >> "$output"; done
  exit 0
fi

# NUL-delimited with quotePath off: git otherwise C-quotes non-ASCII paths, which breaks every pattern below.
# --no-renames lists both sides of a move, so moving a file out of a policed path still runs its checks.
# A failed diff runs everything instead of silently reporting "nothing changed".
changed=$(mktemp)
trap 'rm -f "$changed"' EXIT
if ! git -c core.quotePath=false diff --name-only -z --no-renames "$base" "${HEAD_SHA:-HEAD}" > "$changed"; then
  for key in "${keys[@]}"; do printf '%s=true\n' "$key" >> "$output"; done
  exit 0
fi

declare -A hit
while IFS= read -r -d '' path; do
  [[ "$path" == .github/workflows/ci.yml || "$path" == .github/scripts/classify-ci-changes.sh ]] && hit[all]=1
  [[ "$path" == AGENTS.md || "$path" == CLAUDE.md || "$path" == docs/governance/* || "$path" == scripts/lint-pr-governance.py || "$path" == tests/test_lint_pr_governance.py || "$path" == .github/PULL_REQUEST_TEMPLATE.md || "$path" == .github/ISSUE_TEMPLATE/* || "$path" == .github/CODEOWNERS ]] && hit[plan]=1
  # Harness directories (adapters and any shadow entry point) and the build-phase checker: a change there must run the plan job.
  lower=${path,,}
  [[ "$lower" == .claude/* || "$lower" == .codex/* || "$lower" == .kilo/* || "$lower" == .kilocode/* || "$lower" == */.claude/* || "$lower" == */.codex/* || "$lower" == */.kilo/* || "$lower" == */.kilocode/* || "$lower" == agents.md || "$lower" == */agents.md || "$lower" == agents.override.md || "$lower" == */agents.override.md || "$lower" == claude.md || "$lower" == */claude.md || "$lower" == claude.local.md || "$lower" == */claude.local.md || "$lower" == gemini.md || "$lower" == */gemini.md || "$path" == scripts/check-build-phase-adapters.py || "$path" == tests/test_build_phase_adapters.py || "$path" == scripts/check-agent-contract.py || "$path" == tests/test_check_agent_contract.py || "$path" == scripts/validate-plan-standard-v6.py || "$path" == tests/test_validate_plan_standard_v6.py || "$path" == scripts/check-app-lane-paths.py || "$path" == tests/test_check_app_lane_paths.py ]] && hit[plan]=1
  [[ "$path" == apps/site/* ]] && hit[site]=1
  [[ "$path" == docs/*.md || "$path" == docs/**/*.md || "$path" == scripts/lint-plan-template.py || "$path" == tests/test_lint_plan_template.py || "$path" == scripts/lint-plan-integrity.py || "$path" == tests/test_lint_plan_integrity.py || "$path" == schemas/ingestion/* || "$path" == tests/test_ingestion_classification_schemas.py || "$path" == scripts/requirements-lint.txt || "$path" == scripts/requirements-plan-tests.txt ]] && hit[plan]=1
  [[ "$path" == kubernetes/* || "$path" == gitops/* || "$path" == docs/architecture/* || "$path" == scripts/lint-namespace* || "$path" == scripts/lint-appproject-* || "$path" == scripts/lint-wave6-* || "$path" == scripts/lint-network-policy-* || "$path" == tests/test_namespace* || "$path" == tests/test_appproject* || "$path" == tests/test_wave6_* || "$path" == tests/test_network_policy_* || "$path" == scripts/check-wave5-wave6-* || "$path" == "docs/Engineering Documents/Initial Stages Plan.txt" || "$path" == tests/test_check_wave5_wave6_* ]] && hit[namespace]=1
  [[ "$path" == kubernetes/infrastructure/monitoring/* || "$path" == scripts/lint-monitoring-* || "$path" == scripts/validate-monitoring-* || "$path" == scripts/irm-bootstrap.py || "$path" == scripts/check-alert-delivery.py || "$path" == tests/test_check_alert_delivery.py || "$path" == scripts/lint-kustomization-* || "$path" == tests/test_monitoring_* || "$path" == tests/test_irm_bootstrap.py || "$path" == tests/test_kustomization_complete.py ]] && hit[monitoring]=1
  [[ "$path" == ansible/roles/argocd-bootstrap/* || "$path" == scripts/test-argocd-app-health.py ]] && hit[argocd]=1
  [[ "$path" == kubernetes/infrastructure/monitoring/vm-readonly.yaml || "$path" == kubernetes/cluster/access/operator.yaml || "$path" == kubernetes/cluster/policies/* || "$path" == scripts/test-vm-readonly-route.py ]] && hit[vm_route]=1
  [[ "$path" == kubernetes/cluster/policies/rbac-guard.yaml || "$path" == kubernetes/cluster/namespaces/active/* || "$path" == kubernetes/cluster/wave6-safeguards/* || "$path" == scripts/test-rbac-guard-admission.py ]] && hit[rbac]=1
  [[ "$path" == ansible/* || "$path" == kubernetes/* || "$path" == gitops/* ]] && hit[yaml]=1
  [[ "$path" == ansible/* || "$path" == scripts/lint-ksops-overlay.py || "$path" == tests/test_node_maintenance.py || "$path" == scripts/check-node-identity.py || "$path" == scripts/check-render-parity.py || "$path" == scripts/render-k3s-config.py || "$path" == tests/test_check_node_identity.py || "$path" == tests/test_render_config_parity.py || "$path" == tests/test_verify_node_identity.py ]] && hit[ansible]=1
  [[ "$path" == kubernetes/platform/object-storage/* || "$path" == gitops/* || "$path" == ansible/inventory/production/group_vars/all.yml || "$path" == scripts/verify-minio-topology.py || "$path" == tests/test_verify_minio_topology.py ]] && hit[minio]=1
  [[ "$path" == kubernetes/cluster/object-safeguards/* || "$path" == kubernetes/cluster/namespaces/active/veridex-object.yaml || "$path" == kubernetes/cluster/policies/rbac-guard.yaml || "$path" == kubernetes/cluster/network-policy/declared/veridex-object/* || "$path" == kubernetes/platform/object-storage/* || "$path" == tools/gate13-minio-acceptance/run-gate13-heal-audit.ps1 || "$path" == scripts/test-object-safeguards-admission.py ]] && hit[object]=1
  [[ "$path" == kubernetes/cluster/network-policy/declared/* || "$path" == kubernetes/cluster/*-safeguards/* || "$path" == scripts/test-declared-network-policies.py ]] && hit[declared]=1
  [[ "$path" == kubernetes/applications/auth-service/* || "$path" == kubernetes/cluster/auth-safeguards/* || "$path" == kubernetes/cluster/namespaces/active/veridex-auth.yaml || "$path" == kubernetes/cluster/policies/* || "$path" == gitops/applications/auth-service.yaml || "$path" == scripts/test-auth-service-admission.py ]] && hit[auth]=1
  # forwardauth: the unit 52 binding contract and the isolated Traefik proof
  # (Traefik's own manifests and the probe namespace's baseline feed it).
  [[ "$path" == tests/forwardauth/* || "$path" == scripts/test-forwardauth-isolated.py || "$path" == kubernetes/infrastructure/ingress/* || "$path" == kubernetes/cluster/policy-test/baseline.yaml ]] && hit[forwardauth]=1
  # spread: the temporal-workers manifests and their two isolated-k3s tests
  # (the spread rule and the EG5 schema check).
  [[ "$path" == kubernetes/applications/temporal-workers/* || "$path" == scripts/test-temporal-worker-spread.sh || "$path" == scripts/test-temporal-workers-schema.sh ]] && hit[spread]=1
  # outbox: the shared outbox library and its PostgreSQL 18 suite (units 53-54);
  # its subject check (D9) also reads the committed stream and user declarations.
  [[ "$path" == packages/go/outbox/* || "$path" == services/nats-jetstream/declarations/* ]] && hit[outbox]=1
  # verification: the VR-1 registry, its anchors and tooling, and the records
  # the anchors hash (evidence, engineering documents, the CODEOWNERS file that
  # must cover the registry). The check is offline and cheap, so it runs on any
  # change that could make an anchor stale.
  [[ "$path" == docs/verification/* || "$path" == scripts/generate-verification-dashboard.py || "$path" == scripts/validate-verification-registry.py || "$path" == tests/test_verification_registry.py || "$path" == docs/evidence/* || "$path" == "docs/Engineering Documents/"* || "$path" == .github/CODEOWNERS || "$path" == scripts/requirements-lint.txt || "$path" == scripts/lint-plan-template.py || "$path" == scripts/lint-plan-integrity.py || "$path" == docs/plan-and-phase-standard.md ]] && hit[verification]=1
done < "$changed"

if [[ ${hit[all]:-0} == 1 ]]; then
  for key in "${keys[@]}"; do printf '%s=true\n' "$key" >> "$output"; done
else
  for key in "${!hit[@]}"; do printf '%s=true\n' "$key" >> "$output"; done
fi
