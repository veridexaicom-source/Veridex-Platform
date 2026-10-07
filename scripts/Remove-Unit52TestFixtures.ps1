<#
.SYNOPSIS
    Removes the disposable unit-52 test fixtures from production auth and
    records the check that nothing remains (plan EG21, gate ledger O35 Q3).
.DESCRIPTION
    New-Unit52TestFixtures.ps1 created one test tenant ('unit52-test-<id>',
    type test), two example.com accounts and their two Bitwarden Login items.
    O35 allows them only for unit 52's live ForwardAuth tests, removed by
    script with the removal proved by reading the data back. This script is
    that cleanup. Derived from Remove-Unit51TestFixtures.ps1 (same transaction,
    order and checks; only the names and counts differ).

    Operator-run with the break-glass kubeconfig. The service's own purge only
    anonymizes a user, so the database part is one scoped SQL transaction as
    the postgres superuser on the auth primary. Raw SQL bypasses the audit log:
    record the run in the break-glass log.
      1. Pin the production cluster; unlock Bitwarden. Read only until step 5.
      2. Find the fixture set from BOTH sources: the two Bitwarden items
         'unit52-test <member1|member2> (<id>)' and the tenant with slug
         'unit52-test-<id>'. Exactly one id may exist across the two, the
         tenant must be type 'test', and every user in it must be one of the
         two example.com fixture emails. Anything else aborts with no change.
      3. Print the inventory (rows per table that will go).
      4. Refuse to run within 20 minutes of the last audited activity of the
         fixtures (their Redis keys, including revoked:user cutoffs, expire
         within 15 minutes).
      5. After confirmation: ONE transaction deletes, in foreign-key order, the
         tenant's departments, groups, memberships, roles, permissions, users
         (and with them sessions, tokens, access-token cutoffs, MFA, WebAuthn,
         API keys) and the tenant. It re-checks the counts inside the
         transaction and rolls back on any surprise. Then the two Bitwarden
         items are deleted (moved to the Bitwarden trash, not purged).
      6. Check that nothing remains and write the evidence file.
    What stays, on purpose: audit_logs and audit_intake rows for this tenant
    and its users (immutable by trigger, no foreign key); the evidence records
    how many remain.

    Idempotent: when nothing remains it says so, checks, and writes evidence.
    A rerun after a partial failure finishes the rest (the database
    transaction is all or nothing; the Bitwarden step can be repeated).

.EXAMPLE
    .\scripts\Remove-Unit52TestFixtures.ps1 -ReportOnly   # read only: what would go
    .\scripts\Remove-Unit52TestFixtures.ps1
#>
[CmdletBinding(SupportsShouldProcess, ConfirmImpact = 'High')]
param(
    [string]$Kubeconfig = (Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'),
    [string]$Bw = 'bw',
    [string]$EvidenceDir = (Join-Path (Split-Path -Parent $PSScriptRoot) 'docs/evidence/unit-52'),
    [switch]$ReportOnly,
    [ValidateRange(0, 1440)][int]$QuietMinutes = 20
)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'VeridexAuthOps.psm1') -Force

$tenantRe = '^unit52-test-([0-9a-f]{8})$'
$itemRe = '^unit52-test (member1|member2) \(([0-9a-f]{8})\)\z'

$context = Connect-VxProductionCluster $Kubeconfig
Write-Host "Target: netcup production cluster (context '$context'), namespace veridex-auth. Unit-52 fixture cleanup$(if ($ReportOnly) { ' (report only, no writes)' })."

function Sql([string]$Text) { return (Invoke-VxAuthSql -Sql $Text) }

# Rows per table for the given tenants (read only). One "name|count" line each.
function Get-Inventory([string]$Nonce) {
    $q = @"
\set nonce '$Nonce'
WITH t AS (SELECT id FROM tenants WHERE slug = 'unit52-test-' || :'nonce'),
     u AS (SELECT id FROM users WHERE tenant_id IN (SELECT id FROM t))
SELECT 'tenants|' || count(*) FROM t
UNION ALL SELECT 'users|' || count(*) FROM u
UNION ALL SELECT 'roles|' || count(*) FROM roles WHERE tenant_id IN (SELECT id FROM t)
UNION ALL SELECT 'permissions|' || count(*) FROM permissions WHERE tenant_id IN (SELECT id FROM t)
UNION ALL SELECT 'groups|' || count(*) FROM groups WHERE tenant_id IN (SELECT id FROM t)
UNION ALL SELECT 'departments|' || count(*) FROM departments WHERE tenant_id IN (SELECT id FROM t)
UNION ALL SELECT 'group_members|' || count(*) FROM group_members WHERE tenant_id IN (SELECT id FROM t) OR user_id IN (SELECT id FROM u)
UNION ALL SELECT 'group_roles|' || count(*) FROM group_roles WHERE group_id IN (SELECT id FROM groups WHERE tenant_id IN (SELECT id FROM t))
UNION ALL SELECT 'user_roles|' || count(*) FROM user_roles WHERE user_id IN (SELECT id FROM u)
UNION ALL SELECT 'user_permissions|' || count(*) FROM user_permissions WHERE user_id IN (SELECT id FROM u)
UNION ALL SELECT 'role_permissions|' || count(*) FROM role_permissions WHERE role_id IN (SELECT id FROM roles WHERE tenant_id IN (SELECT id FROM t))
UNION ALL SELECT 'refresh_tokens|' || count(*) FROM refresh_tokens WHERE user_id IN (SELECT id FROM u)
UNION ALL SELECT 'access_token_cutoffs|' || count(*) FROM access_token_cutoffs WHERE user_id IN (SELECT id FROM u) OR tenant_id IN (SELECT id FROM t)
UNION ALL SELECT 'user_sessions|' || count(*) FROM user_sessions WHERE user_id IN (SELECT id FROM u)
UNION ALL SELECT 'api_keys|' || count(*) FROM api_keys WHERE user_id IN (SELECT id FROM u)
UNION ALL SELECT 'password_reset_tokens|' || count(*) FROM password_reset_tokens WHERE user_id IN (SELECT id FROM u)
UNION ALL SELECT 'user_mfa|' || count(*) FROM user_mfa WHERE user_id IN (SELECT id FROM u)
UNION ALL SELECT 'mfa_recovery_codes|' || count(*) FROM mfa_recovery_codes WHERE user_id IN (SELECT id FROM u)
UNION ALL SELECT 'webauthn_credentials|' || count(*) FROM webauthn_credentials WHERE user_id IN (SELECT id FROM u)
UNION ALL SELECT 'sso_providers|' || count(*) FROM sso_providers WHERE tenant_id IN (SELECT id FROM t)
UNION ALL SELECT 'scim_tokens|' || count(*) FROM scim_tokens WHERE tenant_id IN (SELECT id FROM t)
UNION ALL SELECT 'tenant_admin_settings|' || count(*) FROM tenant_admin_settings WHERE tenant_id IN (SELECT id FROM t)
UNION ALL SELECT 'tenant_quota_usage|' || count(*) FROM tenant_quota_usage WHERE tenant_id IN (SELECT id FROM t)
UNION ALL SELECT 'tenant_entitlements|' || count(*) FROM tenant_entitlements WHERE tenant_id IN (SELECT id FROM t)
UNION ALL SELECT 'tenant_state_transitions|' || count(*) FROM tenant_state_transitions WHERE tenant_id IN (SELECT id FROM t) OR transitioned_by IN (SELECT id FROM u)
UNION ALL SELECT 'tenant_impersonation_sessions|' || count(*) FROM tenant_impersonation_sessions WHERE tenant_id IN (SELECT id FROM t) OR target_user_id IN (SELECT id FROM u) OR actor_user_id IN (SELECT id FROM u)
UNION ALL SELECT 'llm_provider_models_added_by_fixture|' || count(*) FROM llm_provider_models WHERE added_by IN (SELECT id FROM u)
UNION ALL SELECT 'RETAINED audit_logs|' || count(*) FROM audit_logs WHERE tenant_id IN (SELECT id FROM t) OR user_id IN (SELECT id FROM u)
UNION ALL SELECT 'RETAINED audit_intake|' || count(*) FROM audit_intake WHERE tenant_id IN (SELECT id FROM t) OR user_id IN (SELECT id FROM u);
"@
    $inv = [ordered]@{}
    foreach ($line in ((Sql $q) -split "`n")) {
        if ($line -match '^(.+)\|(\d+)\s*$') { $inv[$Matches[1]] = [int]$Matches[2] }
    }
    if ($inv.Count -ne 29) { throw "The inventory returned $($inv.Count) rows, expected 29; refusing to continue." }
    return $inv
}

$previousSession = $env:BW_SESSION
$unlocked = $false
$evidence = $null
$failed = $false
try {
    # ---- 1-2. Find the fixture set from both sources, read only.
    $unlocked = Open-VxBitwarden -Bw $Bw
    $bwItems = @((Invoke-VxNative $Bw @('list', 'items', '--search', 'unit52-test') 'Could not list Bitwarden items.') | ConvertFrom-Json |
        Where-Object { $_.name -match $itemRe -and [int]$_.type -eq 1 })
    $bwNonces = @($bwItems | ForEach-Object { [regex]::Match($_.name, '\(([0-9a-f]{8})\)').Groups[1].Value } | Sort-Object -Unique)

    $tenantRows = @((Sql "SELECT id || ' ' || slug || ' ' || type FROM tenants WHERE slug LIKE '%unit52-test%' OR name LIKE '%unit52-test%' ORDER BY slug;") -split "`n" | Where-Object { $_ })
    $dbNonces = @()
    foreach ($row in $tenantRows) {
        $f = $row -split ' '
        if ($f.Count -ne 3 -or $f[1] -notmatch $tenantRe) { throw "A tenant that mentions 'unit52-test' is not a fixture tenant by name (slug '$($f[1])'); refusing to touch anything." }
        if ($f[2] -ne 'test') { throw "Tenant '$($f[1])' is type '$($f[2])', not 'test'; refusing to touch anything." }
        $dbNonces += $Matches[1]
    }
    $dbNonces = @($dbNonces | Sort-Object -Unique)
    $all = @($bwNonces + $dbNonces | Sort-Object -Unique)
    if ($all.Count -gt 1) { throw "More than one fixture set found (Bitwarden: '$($bwNonces -join ',')', database: '$($dbNonces -join ',')'); resolve by hand first." }
    if ($bwNonces.Count -eq 1 -and $dbNonces.Count -eq 1 -and $bwNonces[0] -ne $dbNonces[0]) { throw 'The Bitwarden items and the tenants belong to different fixture sets; refusing.' }
    if ($bwItems.Count -gt 2) { throw "Found $($bwItems.Count) Bitwarden fixture items, expected at most 2; refusing." }

    $nonce = if ($all.Count -eq 1) { $all[0] } else { $null }
    $before = $null
    $lastMinutes = -1
    $fxIds = ''
    if ($nonce) {
        $before = Get-Inventory $nonce
        # The ids, kept so the retained audit rows can be counted after the
        # tenant and users are gone (the inventory finds them through those
        # rows, so its "after" audit counts are always 0).
        $fxIds = (Sql @"
\set nonce '$nonce'
WITH t AS (SELECT id FROM tenants WHERE slug = 'unit52-test-' || :'nonce')
SELECT coalesce(string_agg(id::text, ','), '') FROM (SELECT id FROM t UNION ALL SELECT id FROM users WHERE tenant_id IN (SELECT id FROM t)) ids;
"@).Trim()
        if ($fxIds -notmatch '^([0-9a-f-]{36})(,[0-9a-f-]{36})*$') { throw "Could not read the fixture ids ('$fxIds'); refusing to continue." }
        # Every user in the fixture tenant must be one of the two fixture emails.
        $q = @"
\set nonce '$nonce'
WITH t AS (SELECT id FROM tenants WHERE slug = 'unit52-test-' || :'nonce')
SELECT count(*) || '|' || count(*) FILTER (WHERE email ~ ('^unit52-(member1|member2)-' || :'nonce' || '@example[.]com$')) FROM users WHERE tenant_id IN (SELECT id FROM t);
"@
        $u = ((Sql $q).Trim()) -split '\|'
        if ($u[0] -ne $u[1]) { throw "The fixture tenants hold $($u[0]) users but only $($u[1]) are fixture accounts; refusing to delete a real account." }
        if ($before['llm_provider_models_added_by_fixture'] -ne 0) { throw 'A fixture user is referenced by llm_provider_models.added_by; refusing.' }
        $lastMinutes = [int]((Sql @"
\set nonce '$nonce'
WITH t AS (SELECT id FROM tenants WHERE slug = 'unit52-test-' || :'nonce'),
     u AS (SELECT id FROM users WHERE tenant_id IN (SELECT id FROM t))
SELECT COALESCE(floor(extract(epoch FROM (now() - max(created_at))) / 60)::int, -1) FROM audit_logs WHERE tenant_id IN (SELECT id FROM t) OR user_id IN (SELECT id FROM u);
"@).Trim())
    }

    # ---- 3. Inventory.
    if (-not $nonce) {
        Write-Host 'No fixture set found in Bitwarden or the database: nothing to remove.'
    } else {
        Write-Host "Fixture set ${nonce}: $($bwItems.Count) Bitwarden item(s), $($before['tenants']) tenant(s), $($before['users']) user(s)."
        foreach ($k in $before.Keys) { if ($before[$k] -gt 0 -or $k -like 'RETAINED*') { Write-Host ("  {0,-38} {1}" -f $k, $before[$k]) } }
        Write-Host "  Last audited fixture activity: $(if ($lastMinutes -lt 0) { 'none recorded' } else { "$lastMinutes minute(s) ago" })."
    }
    if ($ReportOnly) { Write-Host 'Report only: nothing was changed.'; return }

    # ---- 4. Quiet period (Redis keys expire within 15 minutes).
    if ($nonce -and $lastMinutes -ge 0 -and $lastMinutes -lt $QuietMinutes) {
        throw "The fixtures were last active $lastMinutes minute(s) ago; wait until $QuietMinutes minutes have passed so their Redis keys (TTL up to 15 minutes) have expired, then run again."
    }

    # ---- 5. The writes.
    if ($nonce -and -not $PSCmdlet.ShouldProcess("fixture set $nonce in production auth ($($before['tenants']) tenants, $($before['users']) users, $($bwItems.Count) Bitwarden items)", 'Delete the unit-52 test fixtures (raw SQL as the postgres superuser, bypassing the audit log)')) { return }

    if ($nonce -and $before['tenants'] -gt 0) {
        $tx = @"
\set nonce '$nonce'
\set expect_tenants '$($before['tenants'])'
\set expect_users '$($before['users'])'
BEGIN;
SELECT set_config('fx.nonce', :'nonce', true), set_config('fx.expect_tenants', :'expect_tenants', true), set_config('fx.expect_users', :'expect_users', true) \gset fxcfg_
CREATE TEMP TABLE fx_t ON COMMIT DROP AS SELECT id FROM tenants
  WHERE slug = 'unit52-test-' || :'nonce' AND type = 'test';
CREATE TEMP TABLE fx_u ON COMMIT DROP AS SELECT id FROM users
  WHERE tenant_id IN (SELECT id FROM fx_t)
    AND email ~ ('^unit52-(member1|member2)-' || :'nonce' || '@example[.]com$');
DO `$`$ BEGIN
  IF (SELECT count(*) FROM fx_t) <> current_setting('fx.expect_tenants')::int THEN RAISE EXCEPTION 'expected % fixture tenants, found %', current_setting('fx.expect_tenants'), (SELECT count(*) FROM fx_t); END IF;
  IF (SELECT count(*) FROM fx_u) <> current_setting('fx.expect_users')::int THEN RAISE EXCEPTION 'expected % fixture users, found %', current_setting('fx.expect_users'), (SELECT count(*) FROM fx_u); END IF;
  IF (SELECT count(*) FROM users WHERE tenant_id IN (SELECT id FROM fx_t)) <> (SELECT count(*) FROM fx_u) THEN RAISE EXCEPTION 'a non-fixture user is in a fixture tenant'; END IF;
END `$`$;
DELETE FROM tenant_impersonation_sessions WHERE tenant_id IN (SELECT id FROM fx_t) OR target_user_id IN (SELECT id FROM fx_u) OR actor_user_id IN (SELECT id FROM fx_u);
DELETE FROM tenant_state_transitions WHERE tenant_id IN (SELECT id FROM fx_t) OR transitioned_by IN (SELECT id FROM fx_u);
DELETE FROM scim_tokens WHERE tenant_id IN (SELECT id FROM fx_t) OR created_by IN (SELECT id FROM fx_u);
DELETE FROM sso_providers WHERE tenant_id IN (SELECT id FROM fx_t) OR created_by IN (SELECT id FROM fx_u);
DELETE FROM tenant_admin_settings WHERE tenant_id IN (SELECT id FROM fx_t) OR updated_by IN (SELECT id FROM fx_u);
DELETE FROM tenant_quota_usage WHERE tenant_id IN (SELECT id FROM fx_t);
DELETE FROM tenant_entitlements WHERE tenant_id IN (SELECT id FROM fx_t);
DELETE FROM groups WHERE tenant_id IN (SELECT id FROM fx_t);
DELETE FROM roles WHERE tenant_id IN (SELECT id FROM fx_t);
DELETE FROM permissions WHERE tenant_id IN (SELECT id FROM fx_t);
DELETE FROM users WHERE id IN (SELECT id FROM fx_u);
DELETE FROM departments WHERE tenant_id IN (SELECT id FROM fx_t);
DELETE FROM tenants WHERE id IN (SELECT id FROM fx_t);
DO `$`$ BEGIN
  IF EXISTS (SELECT 1 FROM tenants WHERE slug = 'unit52-test-' || current_setting('fx.nonce')) THEN RAISE EXCEPTION 'a fixture tenant remains'; END IF;
  IF EXISTS (SELECT 1 FROM users WHERE email ~ ('^unit52-(member1|member2)-' || current_setting('fx.nonce') || '@example[.]com$')) THEN RAISE EXCEPTION 'a fixture user remains'; END IF;
END `$`$;
COMMIT;
"@
        [void](Sql $tx)
        Write-Host 'Database: the fixture rows were deleted in one transaction.'
    }

    foreach ($item in $bwItems) {
        [void](Invoke-VxNative $Bw @('delete', 'item', $item.id) "Could not delete Bitwarden item '$($item.name)'.")
        Write-Host "Bitwarden: '$($item.name)' moved to the trash."
    }

    # ---- 6. Check that nothing remains.
    $left = @((Invoke-VxNative $Bw @('list', 'items', '--search', 'unit52-test') 'Could not list Bitwarden items.') | ConvertFrom-Json |
        Where-Object { $_.name -match $itemRe })
    $after = if ($nonce) { Get-Inventory $nonce } else { $null }
    if ($fxIds) {
        $audit = ((Sql @"
\set ids '$fxIds'
SELECT (SELECT count(*) FROM audit_logs WHERE tenant_id = ANY(string_to_array(:'ids', ',')::uuid[]) OR user_id = ANY(string_to_array(:'ids', ',')::uuid[]))
    || '|' ||
       (SELECT count(*) FROM audit_intake WHERE tenant_id = ANY(string_to_array(:'ids', ',')::uuid[]) OR user_id = ANY(string_to_array(:'ids', ',')::uuid[]));
"@).Trim()) -split '\|'
        $after['RETAINED audit_logs'] = [int]$audit[0]
        $after['RETAINED audit_intake'] = [int]$audit[1]
    }
    $remaining = if ($after) { @($after.Keys | Where-Object { $_ -notlike 'RETAINED*' -and $after[$_] -ne 0 }) } else { @() }
    $strays = [int](Sql "SELECT count(*) FROM tenants WHERE slug LIKE '%unit52-test%' OR name LIKE '%unit52-test%';").Trim()
    $ok = ($left.Count -eq 0 -and $remaining.Count -eq 0 -and $strays -eq 0)
    $stamp = [DateTime]::UtcNow.ToString('yyyyMMddTHHmmssZ')
    $lines = [System.Collections.Generic.List[string]]::new()
    $lines.Add('gate: unit-52')
    $lines.Add('check: plan EG21 (ledger O35 Q3), fixture cleanup and recorded check that nothing remains')
    $lines.Add("captured_utc: $stamp")
    $lines.Add("repo_commit: $((& git -C (Split-Path -Parent $PSScriptRoot) rev-parse HEAD 2>$null) -join '')")
    $lines.Add("target_identity: kube-system namespace UID $(Invoke-VxKubectl @('get', 'namespace', 'kube-system', '-o', 'jsonpath={.metadata.uid}') 'Could not read the cluster identity.')")
    $lines.Add("fixture_set: $(if ($nonce) { $nonce } else { 'none found' })")
    $lines.Add('captured_by: owner (break-glass), script scripts/Remove-Unit52TestFixtures.ps1')
    $lines.Add('proof_class: live')
    $lines.Add("result: $(if ($ok) { 'PASS (nothing remains, audit rows retained by design)' } else { 'FAIL' })")
    $lines.Add('limitations: raw SQL as the postgres superuser bypasses the audit log, so this run is in the break-glass log, not the audit table; audit_logs and audit_intake rows for the fixtures remain by design (immutable); Redis was not read, its keys are covered by the quiet-period guard and their TTLs (at most 15 minutes), and an unaudited failed login after the last audited event is not covered; Bitwarden items were moved to the trash, not purged; other tenants were not read; tables with no tenant or user column (idempotency keys, jobs) cannot be attributed to the fixtures and were not examined.')
    $lines.Add('')
    if ($nonce) {
        $lines.Add('rows before / after (retained rows are expected to stay; their after counts use the ids captured before the delete):')
        foreach ($k in $before.Keys) { $lines.Add(("  {0,-38} {1,5} / {2,5}" -f $k, $before[$k], $after[$k])) }
        $lines.Add("last audited fixture activity before the run: $(if ($lastMinutes -lt 0) { 'none recorded' } else { "$lastMinutes minute(s)" }) (quiet period required: $QuietMinutes)")
    } else {
        $lines.Add('no fixture set was found in Bitwarden or the database; nothing was changed.')
    }
    $lines.Add("bitwarden items deleted (to trash): $($bwItems.Count); still listed: $($left.Count)")
    $lines.Add("tenants whose slug or name mentions unit52-test, afterwards: $strays")
    $lines.Add('')
    $lines.Add($(if ($ok) { 'PASS  nothing remains of the fixture set' } else { 'FAIL  something remains (see the counts above)' }))
    $evidence = Join-Path $EvidenceDir "fixture-cleanup-$stamp.txt"
    New-Item -ItemType Directory -Force -Path $EvidenceDir | Out-Null
    [System.IO.File]::WriteAllText($evidence, (($lines -join "`n") + "`n"), [System.Text.UTF8Encoding]::new($false))
    Write-Host ($lines -join "`n")
    Write-Host "wrote $evidence"
    if (-not $ok) { $failed = $true }
}
finally {
    if ($unlocked) { Close-VxBitwarden -Bw $Bw -PreviousSession $previousSession }
    Remove-Variable bwItems, left -ErrorAction SilentlyContinue
}
if ($failed) { exit 1 }
