<#
.SYNOPSIS
    Read-only audit of the live auth database against ledger decision O16
    (the six requirements that gate tenant data and the unit 52 ForwardAuth
    binding), with an evidence file.

.DESCRIPTION
    Operator-run with the break-glass kubeconfig. It needs no Bitwarden and no
    credential: it runs scripts/auth-rls-live-audit.sql as the postgres
    superuser on the auth primary through the same kubectl exec route as
    Invoke-VxAuthSql. Every statement in that file is a SELECT inside a READ
    ONLY transaction that is rolled back; this script refuses to send a file
    that contains a statement that could write, and the first check proves the
    transaction really was read only.

    It checks the parts of O16 that live in the database catalog:
      R1  the runtime role (auth_app) is not superuser or BYPASSRLS, owns no
          table, and the service is connected as it
      R3  every table with row-level security is FORCEd, no admin_bypass
          policy, no policy that admits every row except the owner-only
          definer_lookup, no FORCEd table without a policy
      R4  the cross-tenant SECURITY DEFINER functions are executable by
          auth_app and the owner only
      R5  every table without row-level security carries an rls-exempt reason
    Requirements 2 (tenant bound per checkout or transaction) and 6 (adversarial
    tests as the runtime role) are properties of the code and the tests; see
    docs/evidence/unit-51/o16-requirements-audit-2026-10-05.md.

    Exit 0 only if every check passes. Writes docs/evidence/unit-51/
    o16-live-audit-<utc>.txt.

.EXAMPLE
    .\scripts\Test-AuthRlsLive.ps1
#>
[CmdletBinding()]
param(
    [string]$Kubeconfig = (Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'),
    [string]$EvidenceDir = (Join-Path (Split-Path -Parent $PSScriptRoot) 'docs/evidence/unit-51')
)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'VeridexAuthOps.psm1') -Force

$sqlPath = Join-Path $PSScriptRoot 'auth-rls-live-audit.sql'
$sql = [System.IO.File]::ReadAllText($sqlPath)
# Fail closed: nothing that could write may be sent to the production database.
$writes = [regex]::Matches($sql, '(?im)^\s*(insert|update|delete|alter|create|drop|grant|revoke|truncate|copy|vacuum|call|do)\b') | ForEach-Object { $_.Value.Trim() }
if ($writes) { throw "Refusing to run: $sqlPath contains statement(s) that could write: $($writes -join ', ')." }
if ($sql -notmatch '(?im)^BEGIN READ ONLY;' -or $sql -notmatch '(?im)^ROLLBACK;') { throw "Refusing to run: $sqlPath is not wrapped in BEGIN READ ONLY ... ROLLBACK." }

$context = Connect-VxProductionCluster $Kubeconfig
Write-Host "Target: netcup production cluster (context '$context'), namespace veridex-auth. Read-only O16 audit of the auth database."

$out = Invoke-VxAuthSql -Sql $sql
$rows = @($out -split "`n" | Where-Object { $_ -match '^R\d+[a-z]? .+\|(PASS|FAIL|INFO)\|' } | ForEach-Object {
        $f = $_ -split '\|', 3
        [pscustomobject]@{ Id = $f[0]; Result = $f[1]; Detail = $f[2] }
    })
$expected = 12
if ($rows.Count -ne $expected) { throw "The audit returned $($rows.Count) check lines, expected $expected; refusing to report a result." }

foreach ($r in $rows) { Write-Host ("{0,-4} {1}  [{2}]" -f $r.Result, $r.Id, $r.Detail) }
$failed = @($rows | Where-Object Result -eq 'FAIL')
$stamp = [DateTime]::UtcNow.ToString('yyyyMMddTHHmmssZ')
$lines = [System.Collections.Generic.List[string]]::new()
$lines.Add('gate: unit-51')
$lines.Add('check: ledger O16, the catalog-level requirements (1, 3, 4, 5), read only')
$lines.Add("captured_utc: $stamp")
$lines.Add("repo_commit: $((& git -C (Split-Path -Parent $PSScriptRoot) rev-parse HEAD 2>$null) -join '')")
$lines.Add("target_identity: kube-system namespace UID $(Invoke-VxKubectl @('get', 'namespace', 'kube-system', '-o', 'jsonpath={.metadata.uid}') 'Could not read the cluster identity.')")
$lines.Add('captured_by: owner (break-glass), script scripts/Test-AuthRlsLive.ps1 running scripts/auth-rls-live-audit.sql')
$lines.Add('proof_class: live (read only: SELECTs in a READ ONLY transaction, rolled back)')
$lines.Add("result: $(if ($failed.Count) { "FAIL ($($failed.Count) of the checks)" } else { 'PASS (every check)' })")
$lines.Add('limitations: R1c shows the connections open at that moment and that one of them is auth_app; it cannot say which pod holds it, and it assumes only auth-service connects as auth_app. R5 excludes schema_migrations (the migration tool''s own table) by name, as the CI lint does. Requirements 2 and 6 are not catalog properties and are not checked here. Only the auth database was read.')
$lines.Add('')
foreach ($r in $rows) { $lines.Add(("{0,-4} {1}  [{2}]" -f $r.Result, $r.Id, $r.Detail)) }
$lines.Add('')
$lines.Add($(if ($failed.Count) { 'FAIL  at least one O16 catalog check failed (see above)' } else { 'PASS  every O16 catalog check passed' }))
$evidence = Join-Path $EvidenceDir "o16-live-audit-$stamp.txt"
New-Item -ItemType Directory -Force -Path $EvidenceDir | Out-Null
[System.IO.File]::WriteAllText($evidence, (($lines -join "`n") + "`n"), [System.Text.UTF8Encoding]::new($false))
Write-Host "wrote $evidence"
if ($failed.Count) { exit 1 }
