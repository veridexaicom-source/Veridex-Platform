<#
.SYNOPSIS
    Creates (or reconciles) the auth-service platform superadmin, with its
    password, TOTP secret and recovery codes held in Bitwarden.

.DESCRIPTION
    Operator-run, break-glass. Order, chosen so no credential can be lost:

      1. Unlock Bitwarden. Reuse the Login item 'Veridex Auth - Platform
         Superadmin', or create it with a new random password BEFORE anything
         touches the database.
      2. Port-forward to auth-service (proved by its JWKS) and try that
         credential. If it already logs in, the account is not touched.
      3. Otherwise hash the password locally (cmd/hashpw, the service's own
         bcrypt) and seed the account in the System tenant with the
         'superadmin' and 'tenant-admin' roles, sending only the hash, over
         kubectl exec stdin, to psql on the auth CNPG primary -- the same
         bootstrap as services/auth-service/scripts/seed-admin.sh.
      4. Enroll TOTP MFA if it is not enrolled: the otpauth URI is written to
         the Bitwarden item before confirming, and the recovery codes into its
         notes straight after. Then prove a fresh login needs, and passes, MFA.

    Safe to re-run: each step checks before it acts. The password, TOTP secret
    and recovery codes are never printed, logged or passed as arguments.

    Raw SQL bypasses auth-service's audit log (as seed-admin.sh does); this is
    the bootstrap path only. Record each run as a break-glass action.

.EXAMPLE
    .\scripts\New-AuthSuperadmin.ps1 -Email 'you@example.org'
#>
[CmdletBinding(SupportsShouldProcess)]
param(
    [Parameter(Mandatory)][string]$Email,
    [string]$Kubeconfig = (Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'),
    [ValidatePattern('^[A-Za-z0-9 .-]{1,64}$')][string]$DisplayName = 'Platform Admin',
    [ValidateRange(1024, 65535)][int]$LocalPort = 18080,
    [string]$Bw = 'bw'
)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'VeridexAuthOps.psm1') -Force

$Email = $Email.Trim().ToLowerInvariant()
if (-not (Test-VxEmail $Email)) { throw "'$Email' is not an acceptable email address." }
$itemName = 'Veridex Auth - Platform Superadmin'
$tenantId = Get-VxSystemTenantId
$serviceDir = Join-Path (Split-Path $PSScriptRoot -Parent) 'services/auth-service'

foreach ($tool in 'kubectl', 'go') {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) { throw "'$tool' is required on PATH." }
}
Assert-VxProductionCluster $Kubeconfig
Write-Host "Target: netcup production cluster, namespace veridex-auth. Account: $Email (System tenant)."
if (-not $PSCmdlet.ShouldProcess("$Email in production auth", 'Create or reconcile the platform superadmin')) { return }

$previousSession = $env:BW_SESSION
$unlocked = $false
$forward = $null
try {
    $unlocked = Open-VxBitwarden -Bw $Bw
    $folderId = Get-VxBwFolderId -Bw $Bw

    # 1. Credential custody first.
    $item = Get-VxBwLoginItem -Name $itemName -Bw $Bw
    if ($item) {
        if ($item.login.username -cne $Email) {
            throw "Bitwarden item '$itemName' is for '$($item.login.username)', not '$Email'. Refusing to change it; resolve by hand."
        }
        Write-Host 'Bitwarden: existing item reused.'
    } else {
        $notes = "auth-service platform superadmin (System tenant $tenantId), roles superadmin + tenant-admin. " +
            "Created $([DateTime]::UtcNow.ToString('yyyy-MM-dd')) by scripts/New-AuthSuperadmin.ps1."
        $item = New-VxBwLoginItem -Name $itemName -FolderId $folderId -Username $Email -Password (New-VxPassword) -Notes $notes -Reprompt -Bw $Bw
        Write-Host 'Bitwarden: new item created.'
    }
    $password = $item.login.password
    $totpSecret = if (Get-VxField $item.login 'totp') { Get-VxTotpSecretFromUri $item.login.totp } else { $null }

    # 2. Does the held credential already work?
    $forward = Start-VxAuthPortForward -Kubeconfig $Kubeconfig -LocalPort $LocalPort
    $probe = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/token/create' -Body @{ email = $Email; password = $password }

    if ($probe.Status -eq 200) {
        Write-Host 'Account: already exists and the Bitwarden password is current; not re-seeded.'
    } else {
        # 3. Seed. Only the bcrypt hash leaves this machine.
        $hash = ($password | & go -C $serviceDir run ./cmd/hashpw 2>$null)
        if ($LASTEXITCODE -ne 0 -or $hash -cnotmatch '^\$2[aby]\$12\$[./A-Za-z0-9]{53}$') { throw 'Local password hashing failed.' }
        $sql = @"
\set tenant_id '$tenantId'
\set admin_email '$Email'
\set admin_hash '$hash'
\set admin_name '$DisplayName'
BEGIN;
INSERT INTO users (id, tenant_id, email, password_hash, display_name, status, created_at, updated_at)
VALUES (gen_random_uuid(), :'tenant_id', :'admin_email', :'admin_hash', :'admin_name', 'active', NOW(), NOW())
ON CONFLICT (tenant_id, email) DO UPDATE SET
  password_hash = EXCLUDED.password_hash, display_name = EXCLUDED.display_name,
  deleted_at = NULL, status = 'active', updated_at = NOW()
WHERE users.deleted_at IS NOT NULL OR users.password_hash IS DISTINCT FROM EXCLUDED.password_hash;
-- Unlike seed-admin.sh, the roles are pinned to the System tenant: a tenant
-- may create its own role named 'superadmin', which must never be granted.
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.tenant_id = u.tenant_id
WHERE u.tenant_id = :'tenant_id' AND u.email = :'admin_email' AND r.name IN ('superadmin', 'tenant-admin')
ON CONFLICT (user_id, role_id) DO NOTHING;
COMMIT;
SELECT u.id,
       (SELECT string_agg(r.name, ',' ORDER BY r.name) FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = u.id),
       coalesce((SELECT m.totp_enabled FROM user_mfa m WHERE m.user_id = u.id), false)
FROM users u WHERE u.tenant_id = :'tenant_id' AND u.email = :'admin_email' AND u.deleted_at IS NULL;
"@
        $result = (Invoke-VxAuthSql -Kubeconfig $Kubeconfig -Sql $sql).Trim()
        Remove-Variable sql, hash
        $fields = $result -split '\|'
        if ($fields.Count -ne 3 -or $fields[1] -ne 'superadmin,tenant-admin') { throw "Seed verification failed: '$result'." }
        Write-Host "Account: seeded (user $($fields[0]), roles $($fields[1]))."
        if ($fields[2] -eq 't' -and -not $totpSecret) {
            throw 'The account already has MFA enrolled, but the Bitwarden item holds no TOTP secret. Reset its MFA deliberately before re-running.'
        }
        $probe = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/token/create' -Body @{ email = $Email; password = $password }
        if ($probe.Status -ne 200) { throw "Login after seeding failed: $(Get-VxProblem $probe)" }
    }

    # 4. MFA.
    $mfaPending = [bool](Get-VxField $probe.Json 'mfa_required')
    if ($mfaPending) {
        if (-not $totpSecret) { throw 'MFA is enrolled but the Bitwarden item holds no TOTP secret.' }
        Write-Host 'MFA: already enrolled.'
    } else {
        $token = Get-VxField $probe.Json 'access_token'
        if (-not $token) { throw "Login returned no token: $(Get-VxProblem $probe)" }
        $enroll = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/user/mfa/totp/enroll' -AccessToken $token -TenantId $tenantId
        $otpauth = Get-VxField $enroll.Json 'otpauth_url'
        if ($enroll.Status -notin @(200, 201) -or -not $otpauth) { throw "MFA enrollment failed: $(Get-VxProblem $enroll)" }
        $item.login.totp = $otpauth
        $item = Set-VxBwItem -Item $item -Bw $Bw
        $totpSecret = Get-VxTotpSecretFromUri $item.login.totp
        Write-Host 'MFA: TOTP secret saved to Bitwarden.'

        $confirm = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/user/mfa/totp/confirm' -AccessToken $token -TenantId $tenantId -Body @{ code = (Get-VxTotpCode $totpSecret) }
        $codes = @(Get-VxField $confirm.Json 'recovery_codes')
        if ($confirm.Status -notin @(200, 201) -or $codes.Count -eq 0) { throw "MFA confirmation failed: $(Get-VxProblem $confirm)" }
        $item.notes = "$($item.notes)`n`nMFA recovery codes (one use each, issued $([DateTime]::UtcNow.ToString('yyyy-MM-dd'))):`n" + ($codes -join "`n")
        $item = Set-VxBwItem -Item $item -Bw $Bw
        Remove-Variable confirm, token, codes
        Write-Host "MFA: enrolled; recovery codes saved to Bitwarden."
        Wait-VxNextTotpStep
    }

    # Proof: a fresh login now requires MFA, and the held TOTP secret passes it.
    $check = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/token/create' -Body @{ email = $Email; password = $password }
    if (-not ($check.Status -eq 200 -and (Get-VxField $check.Json 'mfa_required'))) {
        throw "A fresh login did not require MFA: $(Get-VxProblem $check)"
    }
    [void](Connect-VxAuth -Port $LocalPort -Email $Email -Password $password -TotpSecret $totpSecret)
    Write-Host 'Verified: password + TOTP from Bitwarden log in; MFA is required.'
}
finally {
    Stop-VxAuthPortForward $forward
    if ($unlocked) { Close-VxBitwarden -Bw $Bw -PreviousSession $previousSession }
    Remove-Variable password, totpSecret, item, probe, check, enroll -ErrorAction SilentlyContinue
}
