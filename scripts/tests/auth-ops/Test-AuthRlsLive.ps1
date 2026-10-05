<#
.SYNOPSIS
    Test of scripts/Test-AuthRlsLive.ps1 and scripts/auth-rls-live-audit.sql
    against a local, migrated auth database. Touches no real cluster and no vault.

.DESCRIPTION
    Needs Docker and a running Postgres 16 container that has the repo's migrations applied
    and the two production roles (authuser, auth_app), as the Auth Service CI job sets up.
    Name it in $env:RLS_TEST_PG_CONTAINER (database authtest, superuser postgres, auth_app
    password 'test'). 'kubectl' is replaced by fake-kubectl.ps1.

      1. a healthy schema: exit 0, 11 PASS and 1 INFO, an evidence file that says PASS;
      2. the audit changes nothing (a full catalog snapshot is identical before and after);
      3. a table that is not FORCEd: exit 1, an R3a FAIL line, a FAIL evidence file;
      4. a SQL file containing a write statement is refused before any kubectl call;
      5. a SQL file not wrapped in BEGIN READ ONLY is refused;
      6. a kubeconfig for another cluster is refused.

.EXAMPLE
    $env:RLS_TEST_PG_CONTAINER = 'my-auth-pg'; .\scripts\tests\auth-ops\Test-AuthRlsLive.ps1
#>
$ErrorActionPreference = 'Stop'
if (-not $env:RLS_TEST_PG_CONTAINER) { throw 'Set RLS_TEST_PG_CONTAINER to a migrated Postgres test container (see the help).' }
$pgContainer = $env:RLS_TEST_PG_CONTAINER
$here = $PSScriptRoot
$scripts = (Resolve-Path (Join-Path $here '../..')).Path
$work = Join-Path ([System.IO.Path]::GetTempPath()) "rlswrap-$([guid]::NewGuid().ToString('N').Substring(0,8))"
New-Item -ItemType Directory -Path "$work\bin", "$work\ev" | Out-Null
Set-Content (Join-Path "$work\bin" 'kubectl.cmd') "@pwsh -NoProfile -File `"$here\fake-kubectl.ps1`" %*"
$env:PATH = "$work\bin;$env:PATH"
$env:FAKE_ARGLOG = "$work\args.log"; $env:FAKE_CLUSTER_UID = 'd7d8a462-c503-49ed-a1e0-899f372f9465'
$env:FAKE_PG_CONTAINER = $pgContainer; $env:FAKE_PG_DB = 'authtest'
$kube = "$work\kubeconfig.yaml"; Set-Content $kube 'fake-ctx'
$fails = 0
function Check([string]$n, [bool]$ok) { if ($ok) { Write-Host "PASS  $n" } else { Write-Host "FAIL  $n"; $script:fails++ } }
function Psql([string]$q) { ($q | docker exec -i $pgContainer psql -U postgres -d authtest -X -q -t -A -v ON_ERROR_STOP=1) -join "`n" }
function RunAudit([string]$Script) {
    $out = (& pwsh -NoProfile -File $Script -Kubeconfig $kube -EvidenceDir "$work\ev" 2>&1 | Out-String)
    $code = $LASTEXITCODE
    $raw = $out -replace '\[[0-9;]*m', ''
    # PowerShell colours and wraps error text: drop the colour codes and join wrapped lines before matching.
    $out = ($out -replace '\[[0-9;]*m', '') -replace '
?
[ 	]*\|?[ 	]*', ' '
    [pscustomobject]@{ Out = $out; Raw = $raw; Code = $code }
}
function Snap { Psql "SELECT md5(concat_ws('|', (SELECT string_agg(c.relname || c.relrowsecurity::text || c.relforcerowsecurity::text || c.relowner::text, ',' ORDER BY c.relname) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'public'), (SELECT string_agg(policyname || tablename || cmd || coalesce(qual, '') || coalesce(with_check, ''), ',' ORDER BY policyname, tablename) FROM pg_policies), (SELECT string_agg(rolname || rolsuper::text || rolbypassrls::text, ',' ORDER BY rolname) FROM pg_roles), (SELECT string_agg(proname || coalesce(proacl::text, ''), ',' ORDER BY proname) FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE n.nspname = 'public'), (SELECT count(*)::text FROM schema_migrations)))" }
# the running service, stood in for by a held auth_app connection
Start-Process docker -ArgumentList 'exec', '-e', 'PGPASSWORD=test', '-d', $pgContainer, 'psql', '-h', '127.0.0.1', '-U', 'auth_app', '-d', 'authtest', '-c', '"select pg_sleep(300)"' -WindowStyle Hidden
Start-Sleep 3

$snapBefore = Snap
$r = RunAudit (Join-Path $scripts 'Test-AuthRlsLive.ps1')
$ev = @(Get-ChildItem "$work\ev" -Filter 'o16-live-audit-*.txt')
$evText = if ($ev.Count) { Get-Content -Raw $ev[-1].FullName } else { '' }
Check 'healthy schema: exit 0, 11 PASS and 1 INFO, PASS summary' ($r.Code -eq 0 -and ([regex]::Matches($r.Raw, '(?m)^PASS ').Count -eq 11) -and $r.Raw -match '(?m)^INFO ')
Check 'healthy schema: the evidence file says PASS, names the target and limits, and holds no secret' ($ev.Count -eq 1 -and $evText -match 'result: PASS' -and $evText -match 'target_identity: kube-system namespace UID d7d8a462' -and $evText -match 'limitations:' -and $evText -notmatch '(?i)password|BW_SESSION')
Check 'the audit changed nothing: a full catalog snapshot (tables, policies, roles, grants, functions) is identical before and after a run' ($snapBefore -eq (Snap))

# A violation must give exit 1, a FAIL line and a FAIL evidence file.
Psql "ALTER TABLE roles NO FORCE ROW LEVEL SECURITY" | Out-Null
$r2 = RunAudit (Join-Path $scripts 'Test-AuthRlsLive.ps1')
Psql "ALTER TABLE roles FORCE ROW LEVEL SECURITY" | Out-Null
$ev2 = @(Get-ChildItem "$work\ev" -Filter 'o16-live-audit-*.txt' | Sort-Object Name)
Check 'a table that is not FORCEd: exit 1, an R3a FAIL line, and a FAIL evidence file' ($r2.Code -ne 0 -and $r2.Raw -match '(?m)^FAIL R3a' -and $ev2.Count -eq 2 -and (Get-Content -Raw $ev2[-1].FullName) -match 'result: FAIL')

# A file that could write is refused before anything is sent (poisoned copy of the scripts folder).
$copy = Join-Path $work 'scripts'; New-Item -ItemType Directory $copy | Out-Null
Copy-Item "$scripts\*.ps1", "$scripts\*.psm1", "$scripts\*.sql" $copy
Add-Content "$copy\auth-rls-live-audit.sql" "`nDROP TABLE users;`n"
$logBefore = @(Get-Content $env:FAKE_ARGLOG).Count
$r3 = RunAudit (Join-Path $copy 'Test-AuthRlsLive.ps1')
$newCalls = (Get-Content $env:FAKE_ARGLOG | Select-Object -Skip $logBefore) -join "`n"
Check 'a SQL file containing a write statement is refused, and no kubectl call was made' ($r3.Code -ne 0 -and $r3.Out -match '(?i)drop' -and $newCalls -notmatch 'kubectl')
# A file without the read-only wrapper is refused.
(Get-Content "$scripts\auth-rls-live-audit.sql" -Raw) -replace '(?m)^BEGIN READ ONLY;', 'BEGIN;' | Set-Content "$copy\auth-rls-live-audit.sql"
$logBefore4 = @(Get-Content $env:FAKE_ARGLOG).Count
$r4 = RunAudit (Join-Path $copy 'Test-AuthRlsLive.ps1')
Check 'a SQL file that is not wrapped in BEGIN READ ONLY is refused, with no kubectl call' ($r4.Code -ne 0 -and $r4.Out -match 'READ\s+ONLY' -and (@(Get-Content $env:FAKE_ARGLOG).Count) -eq $logBefore4)
# A wrong cluster is refused before the audit runs.
$env:FAKE_CLUSTER_UID = '00000000-dead-beef-0000-000000000000'
$r5 = RunAudit (Join-Path $scripts 'Test-AuthRlsLive.ps1')
$env:FAKE_CLUSTER_UID = 'd7d8a462-c503-49ed-a1e0-899f372f9465'
Check 'a kubeconfig for another cluster is refused' ($r5.Code -ne 0 -and $r5.Raw -notmatch '(?m)^PASS ')
Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
if ($fails) { Write-Host "$fails check(s) failed."; exit 1 }
Write-Host 'All wrapper checks passed.'
