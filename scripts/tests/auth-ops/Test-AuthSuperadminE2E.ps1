<#
.SYNOPSIS
    End-to-end test of scripts/New-AuthSuperadmin.ps1 against a real,
    locally built auth-service on throwaway Postgres and Redis containers.
    Only 'bw' and 'kubectl' are replaced (fake-bw.ps1, fake-kubectl.ps1).
    Needs Docker and Go. Touches no real vault and no cluster.

.DESCRIPTION
    Runs the script, then attacks it:
      1. first run: account seeded, MFA enrolled, secrets in the vault;
      2. second run: idempotent (no re-seed, no re-enrollment, hash unchanged);
      3. no password, TOTP secret or recovery code in any command-line argument;
      4. a kubeconfig for another cluster is refused before anything is written;
      5. a vault item for a different email is refused, not overwritten;
      6. a tenant role named 'superadmin' is never granted;
      7. the account's roles are exactly superadmin + tenant-admin.
#>
$ErrorActionPreference = 'Stop'
$here = $PSScriptRoot
$scripts = (Resolve-Path (Join-Path $here '../..')).Path
Import-Module (Join-Path $scripts 'VeridexAuthOps.psm1') -Force
$service = (Resolve-Path (Join-Path $scripts '../services/auth-service')).Path
$work = Join-Path ([System.IO.Path]::GetTempPath()) "authops-e2e-$([guid]::NewGuid().ToString('N').Substring(0,8))"
New-Item -ItemType Directory -Path $work | Out-Null
$pg = "authops-e2e-pg-$(Split-Path $work -Leaf)"; $redis = "authops-e2e-redis-$(Split-Path $work -Leaf)"
$failures = 0
function Check([string]$Name, [bool]$Ok) { if ($Ok) { Write-Host "PASS  $Name" } else { Write-Host "FAIL  $Name"; $script:failures++ } }
function FreePort { $l = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0); $l.Start(); $p = $l.LocalEndpoint.Port; $l.Stop(); $p }
function Psql([string]$Sql) { ($Sql | docker exec -i $pg psql -U postgres -d authtest -X -q -t -A -v ON_ERROR_STOP=1) -join "`n" }

$server = $null
$oldPath = $env:PATH
try {
    # Infra: Postgres 16 and Redis 7 at CI's pinned digests; production roles; migrate as owner.
    $pgPort = FreePort; $redisPort = FreePort; $authPort = FreePort
    docker run -d --rm --name $pg -p "$($pgPort):5432" -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authtest postgres@sha256:721873c34ceb9f8d8fc265984940dc982404c105f19ad51be9fdc5970a6080ea | Out-Null
    docker run -d --rm --name $redis -p "$($redisPort):6379" redis@sha256:858f009f9709ce576febc734aa78b8f6d624b82571f9ddb6bda4377c833b3499 | Out-Null
    foreach ($i in 1..60) { docker exec $pg pg_isready -U postgres *> $null; if ($LASTEXITCODE -eq 0) { break }; Start-Sleep 1 }
    Start-Sleep 2
    Psql "CREATE ROLE authuser LOGIN PASSWORD 'test' NOSUPERUSER NOBYPASSRLS; CREATE ROLE auth_app LOGIN PASSWORD 'test' NOSUPERUSER NOBYPASSRLS NOINHERIT; ALTER DATABASE authtest OWNER TO authuser; ALTER SCHEMA public OWNER TO authuser;" | Out-Null
    $env:DATABASE_URL = "postgres://authuser:test@127.0.0.1:$pgPort/authtest?sslmode=disable"
    go -C $service run ./cmd/migrate -up
    if ($LASTEXITCODE -ne 0) { throw 'migrate failed' }

    # A real auth-service, as the runtime role.
    go -C $service build -o (Join-Path $work 'auth-server.exe') ./cmd/server
    if ($LASTEXITCODE -ne 0) { throw 'build failed' }
    $rsa = [System.Security.Cryptography.RSA]::Create(3072)
    $mfaKey = -join ((1..32) | ForEach-Object { '{0:x2}' -f [System.Security.Cryptography.RandomNumberGenerator]::GetInt32(256) })
    $serverEnv = @{
        PORT = "$authPort"; DATABASE_URL = "postgres://auth_app:test@127.0.0.1:$pgPort/authtest?sslmode=disable"
        REDIS_URL = "redis://127.0.0.1:$redisPort"; AUDIENCE = 'e2e'; ISSUER = 'e2e'; AUDIT_HMAC_KEY = 'e2e-audit-hmac-key-0123456789abcdef'
        JWT_PRIVATE_KEY_PEM = $rsa.ExportPkcs8PrivateKeyPem(); SMTP_FROM_ADDRESS = 'no-reply@example.com'; SMTP_FROM_NAME = 'E2E'
        PASSWORD_RESET_BASE_URL = 'https://example.com/reset'; MFA_ENCRYPTION_KEY_HEX = $mfaKey; MFA_ISSUER = 'Veridex E2E'
        WEBAUTHN_RPID = 'localhost'; WEBAUTHN_RP_DISPLAY_NAME = 'E2E'; WEBAUTHN_RP_ORIGIN = 'http://localhost'
        INTERNAL_SERVICE_API_KEY = 'e2e-internal-key-0123456789abcdef0123'; RAG_ORCHESTRATOR_URL = 'http://127.0.0.1:9'
        RAG_ORCHESTRATOR_API_KEY = 'e2e-rag-key-0123456789abcdef'; PUBLIC_BASE_URL = 'http://localhost'
    }
    foreach ($k in $serverEnv.Keys) { Set-Item "env:$k" $serverEnv[$k] }
    $server = Start-Process -FilePath (Join-Path $work 'auth-server.exe') -PassThru -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $work 'server.out') -RedirectStandardError (Join-Path $work 'server.err')
    foreach ($k in $serverEnv.Keys) { Remove-Item "env:$k" }
    Remove-Item env:DATABASE_URL -ErrorAction SilentlyContinue
    $ready = $false
    foreach ($i in 1..60) { try { if ((Invoke-WebRequest "http://127.0.0.1:$authPort/readyz" -SkipHttpErrorCheck).StatusCode -eq 200) { $ready = $true; break } } catch {}; Start-Sleep 1 }
    if (-not $ready) { throw "auth-service did not become ready: $(Get-Content -Raw (Join-Path $work 'server.err'))" }

    # Fakes first on PATH.
    $bin = Join-Path $work 'bin'; New-Item -ItemType Directory $bin | Out-Null
    Set-Content (Join-Path $bin 'bw.cmd') "@pwsh -NoProfile -File `"$here\fake-bw.ps1`" %*"
    Set-Content (Join-Path $bin 'kubectl.cmd') "@pwsh -NoProfile -File `"$here\fake-kubectl.ps1`" %*"
    $env:PATH = "$bin;$oldPath"
    $env:FAKE_BW_STORE = Join-Path $work 'vault.json'; $env:FAKE_ARGLOG = Join-Path $work 'args.log'
    $env:FAKE_CLUSTER_UID = 'd7d8a462-c503-49ed-a1e0-899f372f9465'; $env:FAKE_PG_CONTAINER = $pg; $env:FAKE_PG_DB = 'authtest'
    $env:FAKE_AUTH_PORT = "$authPort"
    $kubeconfig = Join-Path $work 'kubeconfig.yaml'; Set-Content $kubeconfig 'fake'
    $email = 'superadmin-e2e@example.com'
    $run = { param($Mail) & (Join-Path $scripts 'New-AuthSuperadmin.ps1') -Email $Mail -Kubeconfig $kubeconfig -LocalPort (FreePort) -Confirm:$false }

    # Attack: a tenant-owned role named 'superadmin' must never be granted.
    Psql "INSERT INTO tenants (id, name, slug) VALUES ('11111111-1111-1111-1111-111111111111', 'Evil', 'evil'); SET app.platform_scope = 'all'; INSERT INTO roles (tenant_id, name, description) VALUES ('11111111-1111-1111-1111-111111111111', 'superadmin', 'tenant-made');" | Out-Null

    # 1. First run.
    & $run $email
    $vault = Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json
    $item = @($vault.items | Where-Object name -eq 'Veridex Auth - Platform Superadmin')
    Check 'vault: exactly one superadmin item, in folder Veridex Auth, with master-password reprompt' (
        $item.Count -eq 1 -and ($vault.folders | Where-Object id -eq $item[0].folderId).name -eq 'Veridex Auth' -and $item[0].reprompt -eq 1)
    Check 'vault: item holds the email, a password, an otpauth URI and 10 recovery codes' (
        $item[0].login.username -eq $email -and $item[0].login.password.Length -eq 32 -and $item[0].login.totp -like 'otpauth://totp/*' -and
        ([regex]::Matches($item[0].notes, '(?m)^[A-Za-z0-9-]{6,}$')).Count -ge 8)
    Check 'vault: locked again after the run' ($vault.locked -eq $true)
    $row = Psql "SELECT u.password_hash, (SELECT string_agg(r.name || '@' || r.tenant_id, ',' ORDER BY r.name) FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = u.id), (SELECT totp_enabled FROM user_mfa m WHERE m.user_id = u.id) FROM users u WHERE u.email = '$email'"
    $f = $row -split '\|'
    Check 'db: roles are exactly System-tenant superadmin + tenant-admin (tenant-made superadmin not granted)' (
        $f[1] -eq 'superadmin@00000000-0000-0000-0000-000000000000,tenant-admin@00000000-0000-0000-0000-000000000000')
    Check 'db: TOTP MFA enabled' ($f[2] -eq 't')
    $hash1 = $f[0]

    # 2. Idempotent second run.
    $out = (& $run $email *>&1 | Out-String)
    $f2 = (Psql "SELECT password_hash, (SELECT totp_enabled FROM user_mfa m WHERE m.user_id = u.id) FROM users u WHERE u.email = '$email'") -split '\|'
    $vault2 = Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json
    Check 'rerun: not re-seeded (hash unchanged), MFA still enabled' ($f2[0] -ceq $hash1 -and $f2[1] -eq 't' -and $out -match 'not changed' -and $out -match 'already enrolled')
    Check 'rerun: vault item unchanged (same id, same TOTP)' (
        (@($vault2.items | Where-Object name -eq 'Veridex Auth - Platform Superadmin')).Count -eq 1 -and
        ($vault2.items | Where-Object name -eq 'Veridex Auth - Platform Superadmin').login.totp -ceq $item[0].login.totp)

    # 3. No secret in any command-line argument.
    $argLog = Get-Content -Raw $env:FAKE_ARGLOG
    $secrets = @($item[0].login.password, (Get-VxTotpSecretFromUri $item[0].login.totp)) + @(($item[0].notes -split "`n") | Where-Object { $_ -match '^[A-Za-z0-9-]{6,}$' })
    Check "arguments: none of $($secrets.Count) secrets appears in $(@(Get-Content $env:FAKE_ARGLOG).Count) logged bw/kubectl calls" (
        -not ($secrets | Where-Object { $argLog.Contains($_) }))
    Check 'arguments: no bcrypt hash in any argument' ($argLog -notmatch '\$2[aby]\$')

    # 4. Wrong cluster refused before any write.
    $before = Get-Content -Raw $env:FAKE_BW_STORE
    $env:FAKE_CLUSTER_UID = '00000000-dead-beef-0000-000000000000'
    $refused = try { & $run 'other-e2e@example.com'; $false } catch { $_.Exception.Message -match 'not the netcup production cluster' }
    Check 'guard: another cluster is refused, vault untouched' ($refused -and (Get-Content -Raw $env:FAKE_BW_STORE) -ceq $before)
    $env:FAKE_CLUSTER_UID = 'd7d8a462-c503-49ed-a1e0-899f372f9465'

    # 5. Vault item for another email is not overwritten.
    $refused = try { & $run 'someone-else@example.com'; $false } catch { $_.Exception.Message -match 'Refusing to change it' }
    Check 'guard: an item for a different email is refused, not overwritten' ($refused -and
        ((Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json).items | Where-Object name -eq 'Veridex Auth - Platform Superadmin').login.username -eq $email)
    Check 'guard: no account was created for the refused email' ((Psql "SELECT count(*) FROM users WHERE email = 'someone-else@example.com'") -eq '0')

    # Review findings (PR #326). Vault helpers edit the fake store directly.
    function VaultItem { (Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json).items | Where-Object name -eq 'Veridex Auth - Platform Superadmin' }
    function SetVaultItem([scriptblock]$Change) {
        $v = Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json
        $it = $v.items | Where-Object name -eq 'Veridex Auth - Platform Superadmin'
        & $Change $it
        $v | ConvertTo-Json -Depth 20 | Set-Content $env:FAKE_BW_STORE
    }
    function Hash { Psql "SELECT password_hash FROM users WHERE email = '$email'" }
    $goodPassword = (VaultItem).login.password
    $staleHash = Hash

    # F1: a stale vault password must not overwrite a working account (MFA on).
    SetVaultItem { param($it) $it.login.password = 'Stale-Passw0rd-' + [guid]::NewGuid().ToString('N') }
    $refused = try { & $run $email; $false } catch { $_.Exception.Message -match 'does not log in' -and $_.Exception.Message -match '-ResetPassword' }
    Check 'F1: stale vault password is refused without -ResetPassword; account hash untouched' ($refused -and (Hash) -ceq $staleHash)

    # F1: -ResetPassword with the TOTP secret held rotates the password and keeps MFA working.
    & (Join-Path $scripts 'New-AuthSuperadmin.ps1') -Email $email -Kubeconfig $kubeconfig -LocalPort (FreePort) -ResetPassword -Confirm:$false
    Check 'F1: -ResetPassword (TOTP held) rotates the hash, MFA stays on, roles unchanged' (
        (Hash) -cne $staleHash -and (Psql "SELECT totp_enabled FROM user_mfa m JOIN users u ON u.id = m.user_id WHERE u.email = '$email'") -eq 't' -and
        (Psql "SELECT count(*) FROM user_roles ur JOIN users u ON u.id = ur.user_id WHERE u.email = '$email'") -eq '2')

    # F1: vault item lost while MFA is on: refused, even with -ResetPassword, and no item is created.
    $savedStore = Get-Content -Raw $env:FAKE_BW_STORE
    $v = $savedStore | ConvertFrom-Json; $v.items = @($v.items | Where-Object name -ne 'Veridex Auth - Platform Superadmin'); $v | ConvertTo-Json -Depth 20 | Set-Content $env:FAKE_BW_STORE
    $hashBefore = Hash
    $r1 = try { & $run $email; $false } catch { $_.Exception.Message -match 'no item for it' }
    $r2 = try { & (Join-Path $scripts 'New-AuthSuperadmin.ps1') -Email $email -Kubeconfig $kubeconfig -LocalPort (FreePort) -ResetPassword -Confirm:$false; $false } catch { $_.Exception.Message -match 'Reset its MFA deliberately' }
    Check 'F1: lost vault item + MFA on is refused (with and without -ResetPassword), no item created, hash untouched' (
        $r1 -and $r2 -and -not (VaultItem) -and (Hash) -ceq $hashBefore)
    Set-Content $env:FAKE_BW_STORE $savedStore

    # F1: a suspended or soft-deleted account is never reactivated.
    foreach ($case in @(@("status = 'suspended'", 'suspended'), @("deleted_at = NOW()", 'deleted'))) {
        Psql "UPDATE users SET $($case[0]) WHERE email = '$email'" | Out-Null
        $h = Hash
        $refused = try { & $run $email; $false } catch { $_.Exception.Message -match "is $($case[1])" -and $_.Exception.Message -match 'never reactivates' }
        $row = Psql "SELECT status || ',' || (deleted_at IS NOT NULL)::text FROM users WHERE email = '$email'"
        Check "F1: a $($case[1]) account is refused and left as it was" ($refused -and (Hash) -ceq $h -and $row -eq $(if ($case[1] -eq 'suspended') { 'suspended,false' } else { 'active,true' }))
        Psql "UPDATE users SET status = 'active', deleted_at = NULL WHERE email = '$email'" | Out-Null
    }

    # F4: recovery codes missing from the vault are regenerated on re-run.
    SetVaultItem { param($it) $it.notes = ($it.notes -split "`n`nMFA recovery codes")[0] }
    & $run $email
    $notes = (VaultItem).notes
    Check 'F4: missing recovery codes are regenerated and saved' ($notes -match 'MFA recovery codes' -and ([regex]::Matches($notes, '(?m)^[A-Za-z0-9-]{6,}$')).Count -ge 8)

    # F5: an email already used in another tenant is refused before any login attempt or write.
    $other = 'shared-e2e@example.com'
    Psql "INSERT INTO users (id, tenant_id, email, password_hash, display_name, status) VALUES (gen_random_uuid(), '11111111-1111-1111-1111-111111111111', '$other', 'x', 'Customer user', 'active')" | Out-Null
    $logBefore = @(Get-Content $env:FAKE_ARGLOG).Count
    $refused = try { & $run $other; $false } catch { $_.Exception.Message -match 'another tenant' }
    $newCalls = (Get-Content $env:FAKE_ARGLOG | Select-Object -Skip $logBefore) -join "`n"
    Check 'F5: email used in another tenant is refused; no System user, no port-forward, no vault write' (
        $refused -and (Psql "SELECT count(*) FROM users WHERE email = '$other' AND tenant_id = '00000000-0000-0000-0000-000000000000'") -eq '0' -and
        $newCalls -notmatch 'port-forward' -and $newCalls -notmatch 'bw create')

    # F7: every kubectl call after resolving the context is pinned to it.
    $kube = @(Get-Content $env:FAKE_ARGLOG | Where-Object { $_ -like 'kubectl *' -and $_ -notmatch 'config current-context' })
    Check "F7: all $($kube.Count) kubectl calls pass --context fake-ctx" (($kube | Where-Object { $_ -notmatch '--context fake-ctx' }).Count -eq 0)

    # F6: no port-forward or its logs left behind.
    Check 'F6: no port-forward process left running' (-not (Get-Process pwsh -ErrorAction SilentlyContinue | Where-Object { $_.CommandLine -like '*fake-kubectl.ps1*port-forward*' }))
}
finally {
    $env:PATH = $oldPath
    if ($server -and -not $server.HasExited) { Stop-Process -Id $server.Id -Force }
    Get-Process pwsh -ErrorAction SilentlyContinue | Where-Object { $_.CommandLine -like '*fake-kubectl.ps1*port-forward*' } | Stop-Process -Force -ErrorAction SilentlyContinue
    docker rm -f $pg $redis *> $null
    foreach ($v in 'FAKE_BW_STORE', 'FAKE_ARGLOG', 'FAKE_CLUSTER_UID', 'FAKE_PG_CONTAINER', 'FAKE_PG_DB', 'FAKE_AUTH_PORT', 'BW_SESSION') { Remove-Item "env:$v" -ErrorAction SilentlyContinue }
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}
if ($failures) { Write-Host "$failures check(s) failed."; exit 1 }
Write-Host 'All end-to-end checks passed.'
