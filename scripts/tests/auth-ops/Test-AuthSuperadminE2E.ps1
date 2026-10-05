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
    $kubeconfig = Join-Path $work 'kubeconfig.yaml'; Set-Content $kubeconfig 'fake-ctx'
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
    Check 'rerun: not re-seeded (hash unchanged), MFA still enabled' ($f2[0] -ceq $hash1 -and $f2[1] -eq 't' -and $out -match 'not changed' -and $out -match 'are current')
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
    function SetVaultItem([scriptblock]$Change, [string]$Name = 'Veridex Auth - Platform Superadmin') {
        $v = Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json
        $it = $v.items | Where-Object name -eq $Name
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


    # ---- Second review (PR #326 re-review): each of these fails with its fix removed.
    function Vars([string]$Hash, [string]$AllowMfa = 'f') {
        "\set tenant_id '00000000-0000-0000-0000-000000000000'`n\set admin_email '$email'`n\set admin_hash '$Hash'`n\set admin_name 'Platform Admin'`n\set allow_mfa '$AllowMfa'`n"
    }
    $otherHash = '$2a$12$' + ('A' * 53)

    # R1: the write-time SQL guards on their own (the PowerShell pre-check never runs here).
    $h = Hash
    Psql ((Vars $otherHash 'f') + (Get-VxSuperadminResetSql)) | Out-Null
    Check 'R1: reset SQL with MFA on and no TOTP held (allow_mfa f) changes nothing' ((Hash) -ceq $h)
    foreach ($case in @(@("status = 'suspended'", 'suspended'), @('deleted_at = NOW()', 'deleted'))) {
        Psql "UPDATE users SET $($case[0]) WHERE email = '$email'" | Out-Null
        Psql ((Vars $otherHash 't') + (Get-VxSuperadminResetSql)) | Out-Null
        Check "R1: reset SQL on a $($case[1]) account changes nothing" ((Hash) -ceq $h)
        Psql "UPDATE users SET status = 'active', deleted_at = NULL WHERE email = '$email'" | Out-Null
    }
    Psql ((Vars $otherHash) + (Get-VxSuperadminCreateSql)) | Out-Null
    Check 'R1: create SQL on an existing account changes nothing and grants nothing' (
        (Hash) -ceq $h -and (Psql "SELECT count(*) FROM user_roles ur JOIN users u ON u.id = ur.user_id WHERE u.email = '$email'") -eq '2')

    # R2: wrong roles are refused before anything is written.
    Psql "DELETE FROM user_roles WHERE user_id = (SELECT id FROM users WHERE email = '$email') AND role_id = (SELECT id FROM roles WHERE name = 'tenant-admin' AND tenant_id = '00000000-0000-0000-0000-000000000000')" | Out-Null
    SetVaultItem { param($it) $it.login.password = 'Stale-Passw0rd-' + [guid]::NewGuid().ToString('N') }
    $h = Hash
    $refused = try { & (Join-Path $scripts 'New-AuthSuperadmin.ps1') -Email $email -Kubeconfig $kubeconfig -LocalPort (FreePort) -ResetPassword -Confirm:$false; $false } catch { $_.Exception.Message -match 'not exactly superadmin \+ tenant-admin' }
    Check 'R2: an account with the wrong roles is refused before the reset writes anything' ($refused -and (Hash) -ceq $h)
    Psql "INSERT INTO user_roles (user_id, role_id) SELECT u.id, r.id FROM users u, roles r WHERE u.email = '$email' AND r.name = 'tenant-admin' AND r.tenant_id = '00000000-0000-0000-0000-000000000000'" | Out-Null
    & (Join-Path $scripts 'New-AuthSuperadmin.ps1') -Email $email -Kubeconfig $kubeconfig -LocalPort (FreePort) -ResetPassword -Confirm:$false | Out-Null

    # R3: a port-forward whose listener belongs to another process is refused, even
    # though that impostor relays to the real service and so serves genuine JWKS.
    $env:FAKE_PF_MODE = 'impostor'
    $refused = try { & $run $email; $false } catch { $_.Exception.Message -match 'Another process is listening' }
    $env:FAKE_PF_MODE = ''
    Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -like '*fake-kubectl.ps1*relay-serve*' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
    Check 'R3: an impostor listener (not kubectl or its child) is refused before any credential is sent' $refused

    # R4: a JWKS answer with no keys is not proof of auth-service.
    $env:FAKE_PF_MODE = 'emptyjwks'
    $refused = try { & $run $email; $false } catch { $_.Exception.Message -match 'without a key list' }
    $env:FAKE_PF_MODE = ''
    Check 'R4: a 200 JWKS with an empty key list is refused' $refused

    # R5: switching the kubeconfig's context mid-run (during the vault unlock)
    # cannot redirect anything: every later call is pinned. Without the pin, the
    # fake would resolve 'evil-ctx' to another cluster and the re-check would fail.
    $tmpErrBefore = @(Get-ChildItem -LiteralPath ([System.IO.Path]::GetTempPath()) -Filter '*.tmp.err' -ErrorAction SilentlyContinue).Count
    $env:FAKE_SWITCH_KUBECONFIG = $kubeconfig
    $ok = try { & $run $email | Out-Null; $true } catch { $false }
    $env:FAKE_SWITCH_KUBECONFIG = ''
    Check 'R5: a context switch mid-run is ignored (run pinned to fake-ctx, completes against it)' ($ok -and (Get-Content -Raw $kubeconfig).Trim() -eq 'evil-ctx')
    Set-Content $kubeconfig 'fake-ctx'
    $tmpErrAfter = @(Get-ChildItem -LiteralPath ([System.IO.Path]::GetTempPath()) -Filter '*.tmp.err' -ErrorAction SilentlyContinue).Count
    Check 'R6: the port-forward leaves no temp log behind' ($tmpErrAfter -le $tmpErrBefore)

    # R7 (finding 1 of the re-review): MFA re-enrolled while the vault still holds
    # the previous enrollment's codes, and every save of the new codes fails. The
    # dead codes must not survive to look current, and the next run must replace them.
    $oldCodes = (Get-VxRecoveryCodeBlock (VaultItem).notes).Codes
    Psql "DELETE FROM user_mfa WHERE user_id = (SELECT id FROM users WHERE email = '$email')" | Out-Null
    $env:FAKE_BW_FAIL_EDIT_MATCH = 'MFA recovery codes'
    $failed = try { & $run $email; $false } catch { $_.Exception.Message -match 'could NOT be saved' }
    $env:FAKE_BW_FAIL_EDIT_MATCH = ''
    Check 'R7: when saving new codes fails, the old enrollment''s codes are already gone from the vault' ($failed -and -not (Get-VxRecoveryCodeBlock (VaultItem).notes))
    $out = (& $run $email *>&1 | Out-String)
    $newCodes = (Get-VxRecoveryCodeBlock (VaultItem).notes).Codes
    Check 'R7: the next run regenerates and saves codes for the current enrollment' (
        $out -match 'missing or stale' -and $newCodes.Count -ge 8 -and -not ($newCodes | Where-Object { $oldCodes -contains $_ }))

    # R8: a save that fails twice then succeeds is retried, not lost.
    SetVaultItem { param($it) $it.notes = Set-VxRecoveryCodeBlock -Notes $it.notes }
    $env:FAKE_BW_FAIL_EDIT_MATCH = 'MFA recovery codes'; $env:FAKE_BW_FAIL_EDIT_FILE = Join-Path $work 'fail-count'; Set-Content $env:FAKE_BW_FAIL_EDIT_FILE 2
    $ok = try { & $run $email | Out-Null; $true } catch { $false }
    $env:FAKE_BW_FAIL_EDIT_MATCH = ''; $env:FAKE_BW_FAIL_EDIT_FILE = ''
    Check 'R8: two failed saves are retried and the codes still land in the vault' ($ok -and (Get-VxRecoveryCodeBlock (VaultItem).notes).Codes.Count -ge 8)

    # R9: a stale codes block (right count, earlier enrollment) is detected, not trusted.
    SetVaultItem { param($it) $it.notes = $it.notes -replace 'enrolled [^;)]+', 'enrolled 2001-01-01T00:00:00.0000000Z' }
    $out = (& $run $email *>&1 | Out-String)
    Check 'R9: a codes block stamped with another enrollment is replaced' ($out -match 'missing or stale')


    # ---- Unit-51 fixtures (New-Unit51TestFixtures.ps1), run as the superadmin created above.
    $fixtures = { & (Join-Path $scripts 'New-Unit51TestFixtures.ps1') -Kubeconfig $kubeconfig -LocalPort (FreePort) -Confirm:$false }
    function FixtureItems { @((Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json).items | Where-Object { $_.name -like 'unit51-test *' }) }
    function Direct([string]$Method, [string]$Path, $Body, [string]$Token, [string]$Tenant) {
        $h = @{}; if ($Token) { $h.Authorization = "Bearer $Token" }; if ($Tenant) { $h['X-Tenant-ID'] = $Tenant }
        $a = @{ Uri = "http://127.0.0.1:$authPort$Path"; Method = $Method; Headers = $h; SkipHttpErrorCheck = $true }
        if ($null -ne $Body) { $a.Body = ($Body | ConvertTo-Json -Compress); $a.ContentType = 'application/json' }
        $r = Invoke-WebRequest @a
        [pscustomobject]@{ Status = [int]$r.StatusCode; Json = $(try { $r.Content | ConvertFrom-Json } catch { $null }) }
    }

    & $fixtures
    $tenantRows = Psql "SELECT slug || ',' || type || ',' || status FROM tenants WHERE slug LIKE 'unit51-test-%' ORDER BY slug"
    $fx = ($tenantRows -split "`n")[0] -replace '^unit51-test-a-([0-9a-f]{8}),.*$', '$1'
    Check 'FX1: two active test tenants, a and b, sharing one fixture id' (
        ($tenantRows -split "`n").Count -eq 2 -and $tenantRows -match "unit51-test-a-$fx,test,active" -and $tenantRows -match "unit51-test-b-$fx,test,active")
    $items = FixtureItems
    Check 'FX1: six Bitwarden items in folder "Veridex Auth - unit51-test", example.com usernames' (
        $items.Count -eq 6 -and -not ($items | Where-Object { $_.login.username -notlike "unit51-*-$fx@example.com" }) -and
        ((Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json).folders | Where-Object id -eq $items[0].folderId).name -eq 'Veridex Auth - unit51-test')
    $roleRows = Psql "SELECT u.email || ':' || coalesce(string_agg(r.name, ',' ORDER BY r.name), '') FROM users u LEFT JOIN user_roles ur ON ur.user_id = u.id LEFT JOIN roles r ON r.id = ur.role_id WHERE u.email LIKE 'unit51-%' GROUP BY u.email ORDER BY u.email"
    # Every new user also gets the tenant's default 'user' role (UserService.Create).
    $want = @(foreach ($l in 'a', 'b') { foreach ($r in 'admin', 'member1', 'member2') { "unit51-$l-$r-$fx@example.com:$(if ($r -eq 'admin') { 'tenant-admin,user' } else { 'user' })" } }) | Sort-Object
    Check 'FX1: six accounts; admins hold exactly tenant-admin + user, members exactly user' ((($roleRows -split "`n") -join '|') -ceq ($want -join '|'))

    # The role really grants tenant-admin authority in its own tenant, and a member is refused.
    $tenantA = Psql "SELECT id FROM tenants WHERE slug = 'unit51-test-a-$fx'"
    $cred = { param($role) $it = FixtureItems | Where-Object name -eq "unit51-test a $role ($fx)"; @{ email = $it.login.username; password = $it.login.password } }
    $adminTok = (Direct POST '/v1/token/create' (& $cred 'admin')).Json.access_token
    $memberTok = (Direct POST '/v1/token/create' (& $cred 'member1')).Json.access_token
    Check 'FX2: tenant admin reads its tenant''s users (200); a member is refused (403)' (
        (Direct GET '/v1/tenant/users' $null $adminTok $tenantA).Status -eq 200 -and (Direct GET '/v1/tenant/users' $null $memberTok $tenantA).Status -eq 403)

    # Idempotent re-run.
    $before = Get-Content -Raw $env:FAKE_BW_STORE
    $usersBefore = Psql "SELECT count(*) FROM users WHERE email LIKE 'unit51-%'"
    & $fixtures | Out-Null
    Check 'FX3: a re-run creates nothing and changes no vault item' (
        (Psql "SELECT count(*) FROM tenants WHERE slug LIKE 'unit51-test-%'") -eq '2' -and (Psql "SELECT count(*) FROM users WHERE email LIKE 'unit51-%'") -eq $usersBefore -and
        (@((Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json).items | Where-Object { $_.name -like 'unit51-test *' } | ForEach-Object { $_.login.password }) -join ',') -ceq
        (@(($before | ConvertFrom-Json).items | Where-Object { $_.name -like 'unit51-test *' } | ForEach-Object { $_.login.password }) -join ','))

    # A fixture account whose Bitwarden item is gone is refused, not recreated.
    $saved = Get-Content -Raw $env:FAKE_BW_STORE
    $v = $saved | ConvertFrom-Json; $v.items = @($v.items | Where-Object name -ne "unit51-test b member2 ($fx)"); $v | ConvertTo-Json -Depth 20 | Set-Content $env:FAKE_BW_STORE
    $refused = try { & $fixtures; $false } catch { $_.Exception.Message -match 'holds no .* item' }
    Check 'FX4: an account without its Bitwarden item is refused; no item or account is recreated' (
        $refused -and -not (FixtureItems | Where-Object name -eq "unit51-test b member2 ($fx)") -and (Psql "SELECT count(*) FROM users WHERE email LIKE 'unit51-%'") -eq $usersBefore)
    Set-Content $env:FAKE_BW_STORE $saved

    # A stored password that no longer logs in is refused.
    SetVaultItem -Name "unit51-test a member1 ($fx)" { param($it) $it.login.password = 'Wrong-Passw0rd-' + [guid]::NewGuid().ToString('N') }
    $refused = try { & $fixtures; $false } catch { $_.Exception.Message -match 'does not log in with its Bitwarden password' }
    Check 'FX5: a fixture account whose stored password fails is refused' $refused
    Set-Content $env:FAKE_BW_STORE $saved

    # A second fixture set is refused rather than mixed with the first.
    Psql "INSERT INTO tenants (id, name, slug, type) VALUES (gen_random_uuid(), 'stray', 'unit51-test-a-deadbeef', 'test')" | Out-Null
    $refused = try { & $fixtures; $false } catch { $_.Exception.Message -match 'More than one unit-51 fixture set' }
    Check 'FX6: a second fixture set is refused' $refused
    Psql "DELETE FROM tenants WHERE slug = 'unit51-test-a-deadbeef'" | Out-Null

    # FX8: tenant A's admin has no authority in tenant B, nor on the platform admin API.
    $tenantB = Psql "SELECT id FROM tenants WHERE slug = 'unit51-test-b-$fx'"
    $adminTok = (Direct POST '/v1/token/create' (& $cred 'admin')).Json.access_token
    Check 'FX8: tenant A''s admin is refused on tenant B (403) and on /v1/admin (403)' (
        (Direct GET '/v1/tenant/users' $null $adminTok $tenantB).Status -eq 403 -and (Direct GET '/v1/admin/users' $null $adminTok).Status -eq 403)

    # FX9: a reused account missing its default role is refused, not reported healthy.
    $m2 = "unit51-b-member2-$fx@example.com"
    $userRole = Psql "SELECT ur.role_id FROM user_roles ur JOIN users u ON u.id = ur.user_id JOIN roles r ON r.id = ur.role_id WHERE u.email = '$m2' AND r.name = 'user'"
    Psql "DELETE FROM user_roles WHERE role_id = '$userRole' AND user_id = (SELECT id FROM users WHERE email = '$m2')" | Out-Null
    $refused = try { & $fixtures; $false } catch { $_.Exception.Message -match [regex]::Escape($m2) -and $_.Exception.Message -match "roles ''" }
    Check 'FX9: a fixture account missing its default role is refused on re-run' $refused
    Psql "INSERT INTO user_roles (user_id, role_id) SELECT id, '$userRole' FROM users WHERE email = '$m2'" | Out-Null

    # No fixture password in any process argument.
    $argLog = Get-Content -Raw $env:FAKE_ARGLOG
    $fxSecrets = @(FixtureItems | ForEach-Object { $_.login.password })
    Check "FX7: none of $($fxSecrets.Count) fixture passwords appears in any bw/kubectl argument" (-not ($fxSecrets | Where-Object { $argLog.Contains($_) }))


    # ---- Unit-51 in-cluster tests (Invoke-Unit51InClusterTests.ps1) against the fixtures above.
    $itOut = (& (Join-Path $scripts 'Invoke-Unit51InClusterTests.ps1') -Kubeconfig $kubeconfig -LocalPort (FreePort) -Confirm:$false *>&1 | Out-String)
    Write-Host ($itOut -split "`n" | Where-Object { $_ -match '^(PASS|FAIL|SKIP) ' } | Out-String)
    foreach ($id in 'T1a', 'T1b', 'T2', 'T3', 'T4', 'T5a', 'T5b', 'T6a', 'T6b', 'T7') {
        Check "IT: $id passes against the real local auth-service" ($itOut -match "(?m)^PASS $([regex]::Escape($id))\s")
    }
    Check 'IT: the T5 test role was deleted at the end' ((Psql "SELECT count(*) FROM roles WHERE name LIKE 'unit51probe-%'") -eq '0')
    $itSecrets = @(FixtureItems | ForEach-Object { $_.login.password })
    Check 'IT: no fixture password in the test output' (-not ($itSecrets | Where-Object { $itOut.Contains($_) }))

    # ---- T16 (deny-wins, live): without the switch, with it, attacks on the one write, and failed writes.
    function DeniedCount { [int](Psql "SELECT count(*) FROM permissions WHERE NOT granted") }
    function RunIT([string[]]$Extra) {
        # A child process, so a thrown error still yields the output and the real exit code.
        $out = (& pwsh -NoProfile -File (Join-Path $scripts 'Invoke-Unit51InClusterTests.ps1') -Kubeconfig $kubeconfig -LocalPort (FreePort) '-Confirm:$false' @Extra 2>&1 | Out-String)
        [pscustomobject]@{ Out = $out; Code = $LASTEXITCODE }
    }
    Check 'T16: without -AllowOwnerSqlWrite the check is skipped and no deny is written' ($itOut -match '(?m)^SKIP T16\s' -and (DeniedCount) -eq 0)

    $t16 = RunIT @('-AllowOwnerSqlWrite')
    Write-Host ($t16.Out -split "`n" | Where-Object { $_ -match '^(PASS|FAIL|SKIP) T16' } | Out-String)
    Check 'T16: T16a passes against the real local auth-service (explicit deny, exact reason)' ($t16.Out -match '(?m)^PASS T16a\s' -and $t16.Out -match 'explicit deny for unit51probe-[0-9a-f]{6}:read')
    Check 'T16: T16b passes (flipping back restores the allow)' ($t16.Out -match '(?m)^PASS T16b\s')
    Check 'T16: the whole run exits 0 and leaves no deny and no probe role' ($t16.Code -eq 0 -and (DeniedCount) -eq 0 -and (Psql "SELECT count(*) FROM roles WHERE name LIKE 'unit51probe-%'") -eq '0')

    # Attack the one write: the function is taken from the script itself and run against the real database.
    $ast = [System.Management.Automation.Language.Parser]::ParseFile((Join-Path $scripts 'Invoke-Unit51InClusterTests.ps1'), [ref]$null, [ref]$null)
    . ([scriptblock]::Create(($ast.FindAll({ param($n) $n -is [System.Management.Automation.Language.FunctionDefinitionAst] -and $n.Name -eq 'Set-ProbeGranted' }, $true) | Select-Object -First 1).Extent.Text))
    [void](Connect-VxProductionCluster $kubeconfig)
    $probeId = Psql "SELECT id FROM permissions WHERE resource_type LIKE 'unit51probe-%' ORDER BY created_at DESC LIMIT 1"
    $tenantAId = Psql "SELECT tenant_id FROM permissions WHERE id = '$probeId'"
    $tenantBId = Psql "SELECT id FROM tenants WHERE slug ~ '^unit51-test-b-[0-9a-f]{8}$'"
    Psql "INSERT INTO permissions (tenant_id, resource_type, action, name) VALUES ('$tenantAId', 'not-a-probe', 'read', 'T16 attack: not a probe')" | Out-Null
    $otherId = Psql "SELECT id FROM permissions WHERE resource_type = 'not-a-probe'"
    function Refused([scriptblock]$Do, [string]$Pattern) { try { & $Do; $false } catch { $_.Exception.Message -match $Pattern } }
    Check 'T16 attack: a probe permission id with the wrong tenant is refused (0 rows) and unchanged' ((Refused { Set-ProbeGranted $probeId $tenantBId 'f' } 'changed 0 rows') -and (DeniedCount) -eq 0)
    Check 'T16 attack: a permission that is not a probe is refused (0 rows) and unchanged' ((Refused { Set-ProbeGranted $otherId $tenantAId 'f' } 'changed 0 rows') -and (DeniedCount) -eq 0)
    Check 'T16 attack: a malformed id (SQL in the id) is refused before any SQL runs' ((Refused { Set-ProbeGranted "$probeId' OR true --" $tenantAId 'f' } 'malformed id') -and (DeniedCount) -eq 0)
    Check 'T16 attack: a value other than t or f is refused' ((Refused { Set-ProbeGranted $probeId $tenantAId 'true' } 'ValidateSet|does not belong') -and (DeniedCount) -eq 0)
    Psql "UPDATE tenants SET slug = 'attack-' || slug WHERE id = '$tenantAId'" | Out-Null
    Check 'T16 attack: a tenant whose slug is not unit51-test-a-<hex> is refused (0 rows)' ((Refused { Set-ProbeGranted $probeId $tenantAId 'f' } 'changed 0 rows') -and (DeniedCount) -eq 0)
    Psql "UPDATE tenants SET slug = substring(slug from 8) WHERE id = '$tenantAId'" | Out-Null
    Psql "DELETE FROM permissions WHERE id = '$otherId'" | Out-Null

    # A flip that lands but is reported as failed (call 1): the run fails, and the cleanup restores the allow.
    $env:FAKE_PSQL_COUNTER = Join-Path $work 'psql-counter-x'; Remove-Item -ErrorAction SilentlyContinue $env:FAKE_PSQL_COUNTER; $env:FAKE_PSQL_FAIL_CALLS = '1'
    $tx = RunIT @('-AllowOwnerSqlWrite')
    Remove-Item env:FAKE_PSQL_FAIL_CALLS
    Check 'T16 fault: a flip that landed but was reported failed fails the run, and the cleanup restores granted = true' ($tx.Code -ne 0 -and $tx.Out -match 'T16 cleanup: probe permission .* restored' -and (DeniedCount) -eq 0 -and (Psql "SELECT count(*) FROM roles WHERE name LIKE 'unit51probe-%'") -eq '0')

    # A restore that never reaches the database (calls 2 and 3): the run fails loudly and names the statement.
    $env:FAKE_PSQL_COUNTER = Join-Path $work 'psql-counter-y'; Remove-Item -ErrorAction SilentlyContinue $env:FAKE_PSQL_COUNTER; $env:FAKE_PSQL_SKIP_CALLS = '2,3'
    $ty = RunIT @('-AllowOwnerSqlWrite')
    Remove-Item env:FAKE_PSQL_SKIP_CALLS
    $left = DeniedCount
    Check 'T16 fault: a restore that cannot run fails the run, reports T16c FAIL and prints the exact statement' ($ty.Code -ne 0 -and $left -eq 1 -and $ty.Out -match '(?m)^FAIL T16c\s' -and $ty.Out -match "UPDATE permissions SET granted = true WHERE id = '[0-9a-f-]{36}'")
    if ($ty.Out -match "(UPDATE permissions SET granted = true WHERE id = '[0-9a-f-]{36}';)") { Psql $Matches[1] | Out-Null }
    Check 'T16 fault: the printed statement, run by hand, restores the allow' ((DeniedCount) -eq 0)
    Remove-Item env:FAKE_PSQL_COUNTER


    # ---- Fixture cleanup (Remove-Unit51TestFixtures.ps1): attacks first, then the real run, then a rerun.
    function CleanSnap { Psql "SELECT (SELECT count(*) FROM tenants) || '/' || (SELECT count(*) FROM users) || '/' || (SELECT count(*) FROM roles) || '/' || (SELECT count(*) FROM permissions) || '/' || (SELECT count(*) FROM user_roles) || '/' || (SELECT count(*) FROM departments) || '/' || (SELECT count(*) FROM refresh_tokens)" }
    function BwStore { Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json }
    function BwFixtureCount { @((BwStore).items | Where-Object { $_.name -like 'unit51-test *' }).Count }
    function RunCleanup([string[]]$Extra) {
        $out = (& pwsh -NoProfile -File (Join-Path $scripts 'Remove-Unit51TestFixtures.ps1') -Kubeconfig $kubeconfig -EvidenceDir (Join-Path $work 'evidence') '-Confirm:$false' @Extra 2>&1 | Out-String)
        [pscustomobject]@{ Out = $out; Code = $LASTEXITCODE }
    }
    $cleanSecrets = @(FixtureItems | ForEach-Object { $_.login.password })

    # Control data that must survive: a real-looking customer tenant with a user, role, permission, department and group.
    Psql "INSERT INTO tenants (id, name, slug) VALUES ('c0ffee00-0000-4000-8000-000000000001', 'Control Corp', 'control-corp-e2e')" | Out-Null
    Psql "INSERT INTO users (id, tenant_id, email, password_hash, display_name) VALUES ('c0ffee00-0000-4000-8000-000000000002', 'c0ffee00-0000-4000-8000-000000000001', 'control@example.org', 'x', 'Control')" | Out-Null
    Psql "INSERT INTO roles (id, tenant_id, name) VALUES ('c0ffee00-0000-4000-8000-000000000003', 'c0ffee00-0000-4000-8000-000000000001', 'control-role')" | Out-Null
    Psql "INSERT INTO permissions (id, tenant_id, resource_type, action, name) VALUES ('c0ffee00-0000-4000-8000-000000000004', 'c0ffee00-0000-4000-8000-000000000001', 'control', 'read', 'control read')" | Out-Null
    Psql "INSERT INTO departments (id, tenant_id, name) VALUES ('c0ffee00-0000-4000-8000-000000000005', 'c0ffee00-0000-4000-8000-000000000001', 'Control dept')" | Out-Null
    Psql "INSERT INTO groups (id, tenant_id, name) VALUES ('c0ffee00-0000-4000-8000-000000000006', 'c0ffee00-0000-4000-8000-000000000001', 'Control group')" | Out-Null
    Psql "INSERT INTO user_roles (user_id, role_id) VALUES ('c0ffee00-0000-4000-8000-000000000002', 'c0ffee00-0000-4000-8000-000000000003')" | Out-Null
    function ControlRows { Psql "SELECT '' || (SELECT count(*) FROM tenants WHERE id = 'c0ffee00-0000-4000-8000-000000000001') || (SELECT count(*) FROM users WHERE id = 'c0ffee00-0000-4000-8000-000000000002') || (SELECT count(*) FROM roles WHERE id = 'c0ffee00-0000-4000-8000-000000000003') || (SELECT count(*) FROM permissions WHERE id = 'c0ffee00-0000-4000-8000-000000000004') || (SELECT count(*) FROM departments WHERE id = 'c0ffee00-0000-4000-8000-000000000005') || (SELECT count(*) FROM groups WHERE id = 'c0ffee00-0000-4000-8000-000000000006') || (SELECT count(*) FROM user_roles WHERE user_id = 'c0ffee00-0000-4000-8000-000000000002')" }
    Check 'CL setup: the control tenant and its six rows exist' ((ControlRows) -eq '1111111')
    $snap0 = CleanSnap; $auditBefore = Psql "SELECT count(*) FROM audit_logs"; $sysUsers = Psql "SELECT count(*) FROM users WHERE tenant_id = '$(Get-VxSystemTenantId)'"

    # 1. Report only: shows the set, changes nothing.
    $r1 = RunCleanup @('-ReportOnly', '-QuietMinutes', '0')
    Check 'CL: -ReportOnly lists the set (2 tenants, 6 users) and changes nothing' ($r1.Code -eq 0 -and $r1.Out -match "Fixture set $fx" -and $r1.Out -match '(?m)^\s+tenants\s+2\s*$' -and $r1.Out -match '(?m)^\s+users\s+6\s*$' -and (CleanSnap) -eq $snap0 -and (BwFixtureCount) -eq 6)

    # 2. The quiet period: the fixtures were active minutes ago, so the default refuses (Redis keys may still live).
    $r2 = RunCleanup @()
    Check 'CL attack: within the quiet period the run is refused and changes nothing' ($r2.Code -ne 0 -and $r2.Out -match 'minute\(s\) ago' -and (CleanSnap) -eq $snap0 -and (BwFixtureCount) -eq 6)

    # 3. A real account hiding in a fixture tenant is never deleted.
    $tenantA = Psql "SELECT id FROM tenants WHERE slug = 'unit51-test-a-$fx'"
    Psql "INSERT INTO users (id, tenant_id, email, password_hash, display_name) VALUES ('c0ffee00-0000-4000-8000-0000000000a1', '$tenantA', 'real.person@example.org', 'x', 'Real')" | Out-Null
    $snapX = CleanSnap
    $r3 = RunCleanup @('-QuietMinutes', '0')
    Check 'CL attack: a non-fixture user inside a fixture tenant aborts the run, nothing changes' ($r3.Code -ne 0 -and $r3.Out -match 'only 6 are fixture accounts' -and (CleanSnap) -eq $snapX -and (BwFixtureCount) -eq 6)
    Psql "DELETE FROM users WHERE id = 'c0ffee00-0000-4000-8000-0000000000a1'" | Out-Null

    # 4. A second fixture set (other nonce) is ambiguous: refuse.
    Psql "INSERT INTO tenants (id, name, slug, type) VALUES ('c0ffee00-0000-4000-8000-0000000000b1', 'unit51-test-a-deadbeef', 'unit51-test-a-deadbeef', 'test')" | Out-Null
    $snapY = CleanSnap
    $r4 = RunCleanup @('-QuietMinutes', '0')
    Check 'CL attack: a second fixture set aborts the run, nothing changes' ($r4.Code -ne 0 -and $r4.Out -match 'More than one fixture set' -and (CleanSnap) -eq $snapY -and (BwFixtureCount) -eq 6)
    Psql "DELETE FROM tenants WHERE id = 'c0ffee00-0000-4000-8000-0000000000b1'" | Out-Null

    # 5. A tenant that merely mentions unit51-test in its name is not a fixture by slug: refuse.
    Psql "INSERT INTO tenants (id, name, slug) VALUES ('c0ffee00-0000-4000-8000-0000000000b2', 'unit51-test oddball', 'oddball-e2e')" | Out-Null
    $snapZ = CleanSnap
    $r5 = RunCleanup @('-QuietMinutes', '0')
    Check 'CL attack: a tenant whose name mentions unit51-test but whose slug is not a fixture slug aborts the run' ($r5.Code -ne 0 -and $r5.Out -match 'not a fixture tenant by name' -and (CleanSnap) -eq $snapZ -and (BwFixtureCount) -eq 6)
    Psql "DELETE FROM tenants WHERE id = 'c0ffee00-0000-4000-8000-0000000000b2'" | Out-Null

    # 6. A fixture tenant that is not type test is never touched.
    Psql "UPDATE tenants SET type = 'customer' WHERE id = '$tenantA'" | Out-Null
    $r6 = RunCleanup @('-QuietMinutes', '0')
    Check 'CL attack: a fixture-named tenant of type customer aborts the run, nothing changes' ($r6.Code -ne 0 -and $r6.Out -match "not 'test'" -and (CleanSnap) -eq $snap0 -and (BwFixtureCount) -eq 6)
    Psql "UPDATE tenants SET type = 'test' WHERE id = '$tenantA'" | Out-Null

    # 7. The vault and the database disagree about the set: refuse.
    $store = BwStore; $victim = @($store.items | Where-Object { $_.name -like 'unit51-test *' })[0]; $origName = $victim.name
    $victim.name = $origName -replace '\([0-9a-f]{8}\)', '(deadbeef)'
    $store | ConvertTo-Json -Depth 20 | Set-Content -LiteralPath $env:FAKE_BW_STORE
    $r7 = RunCleanup @('-QuietMinutes', '0')
    Check 'CL attack: a Bitwarden item of another set aborts the run, nothing changes' ($r7.Code -ne 0 -and $r7.Out -match 'More than one fixture set' -and (CleanSnap) -eq $snap0)
    $store = BwStore; @($store.items | Where-Object { $_.name -like '*(deadbeef)' })[0].name = $origName
    $store | ConvertTo-Json -Depth 20 | Set-Content -LiteralPath $env:FAKE_BW_STORE
    Check 'CL: the vault is back to six fixture items after the attack' ((BwFixtureCount) -eq 6)

    # 8. A failure in the middle of the transaction rolls everything back (a trigger makes the last tenant delete fail).
    Psql "CREATE FUNCTION cl_block() RETURNS trigger LANGUAGE plpgsql AS `$`$ BEGIN RAISE EXCEPTION 'cleanup attack: tenant delete blocked'; END `$`$; CREATE TRIGGER cl_block BEFORE DELETE ON tenants FOR EACH ROW WHEN (OLD.slug LIKE 'unit51-test-b-%') EXECUTE FUNCTION cl_block();" | Out-Null
    $r8 = RunCleanup @('-QuietMinutes', '0')
    Check 'CL attack: a failure at the last statement rolls the whole transaction back (users, roles, tenants all intact)' ($r8.Code -ne 0 -and (CleanSnap) -eq $snap0 -and (BwFixtureCount) -eq 6 -and (Psql "SELECT count(*) FROM tenants WHERE slug LIKE 'unit51-test-%-$fx'") -eq '2')
    Psql "DROP TRIGGER cl_block ON tenants; DROP FUNCTION cl_block();" | Out-Null

    # 9. The real run.
    $r9 = RunCleanup @('-QuietMinutes', '0')
    Write-Host ($r9.Out -split "`n" | Where-Object { $_ -match '^(PASS|FAIL|Database:|Bitwarden:|wrote)' } | Out-String)
    $ev = @(Get-ChildItem (Join-Path $work 'evidence') -Filter 'fixture-cleanup-*.txt' -ErrorAction SilentlyContinue | Sort-Object Name)
    $evText = if ($ev.Count) { Get-Content -Raw $ev[-1].FullName } else { '' }
    Check 'CL: the run exits 0 and reports that nothing remains' ($r9.Code -eq 0 -and $r9.Out -match '(?m)^PASS  nothing remains')
    Check 'CL: no fixture tenant, user, role, permission, department or token is left in the database' (
        (Psql "SELECT count(*) FROM tenants WHERE slug LIKE '%unit51-test%'") -eq '0' -and
        (Psql "SELECT count(*) FROM users WHERE email LIKE 'unit51-%'") -eq '0' -and
        (Psql "SELECT count(*) FROM permissions WHERE resource_type LIKE 'unit51probe-%'") -eq '0' -and
        (Psql "SELECT count(*) FROM roles WHERE name LIKE 'unit51probe-%'") -eq '0')
    Check 'CL: the control tenant and its six rows are untouched' ((ControlRows) -eq '1111111')
    Check 'CL: the System tenant''s users are untouched' ((Psql "SELECT count(*) FROM users WHERE tenant_id = '$(Get-VxSystemTenantId)'") -eq $sysUsers)
    Check 'CL: the audit rows were not deleted (retained by design)' ([int](Psql "SELECT count(*) FROM audit_logs") -ge [int]$auditBefore)
    Check 'CL: the six Bitwarden items are gone from the vault and sit in the trash' ((BwFixtureCount) -eq 0 -and @((BwStore).trash).Count -eq 6)
    Check 'CL: the evidence file says PASS, names the set, and holds no fixture password' ($ev.Count -eq 1 -and $evText -match 'result: PASS' -and $evText -match "fixture_set: $fx" -and -not ($cleanSecrets | Where-Object { $evText.Contains($_) -or $r9.Out.Contains($_) }))
    $argLog2 = Get-Content -Raw $env:FAKE_ARGLOG
    Check 'CL: no fixture password in any bw/kubectl argument of the cleanup' (-not ($cleanSecrets | Where-Object { $argLog2.Contains($_) }))

    # 10. A rerun with nothing left is a clean no-op with its own evidence.
    $r10 = RunCleanup @('-QuietMinutes', '0')
    Check 'CL: a rerun finds nothing to remove, exits 0 and checks again' ($r10.Code -eq 0 -and $r10.Out -match 'nothing to remove' -and $r10.Out -match '(?m)^PASS  nothing remains' -and (ControlRows) -eq '1111111')

    # F6: no port-forward or its logs left behind.
    Check 'F6: no port-forward process left running' (-not (Get-Process pwsh -ErrorAction SilentlyContinue | Where-Object { $_.CommandLine -like '*fake-kubectl.ps1*port-forward*' }))
}
finally {
    $env:PATH = $oldPath
    if ($server -and -not $server.HasExited) { Stop-Process -Id $server.Id -Force }
    Get-Process pwsh -ErrorAction SilentlyContinue | Where-Object { $_.CommandLine -like '*fake-kubectl.ps1*port-forward*' } | Stop-Process -Force -ErrorAction SilentlyContinue
    docker rm -f $pg $redis *> $null
    Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -like '*fake-kubectl.ps1*relay-serve*' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
    foreach ($v in 'FAKE_BW_STORE', 'FAKE_ARGLOG', 'FAKE_CLUSTER_UID', 'FAKE_PG_CONTAINER', 'FAKE_PG_DB', 'FAKE_AUTH_PORT', 'BW_SESSION', 'FAKE_PF_MODE', 'FAKE_SWITCH_KUBECONFIG', 'FAKE_BW_FAIL_EDIT_MATCH', 'FAKE_BW_FAIL_EDIT_FILE', 'FAKE_PSQL_COUNTER', 'FAKE_PSQL_FAIL_CALLS', 'FAKE_PSQL_SKIP_CALLS') { Remove-Item "env:$v" -ErrorAction SilentlyContinue }
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}
if ($failures) { Write-Host "$failures check(s) failed."; exit 1 }
Write-Host 'All end-to-end checks passed.'
