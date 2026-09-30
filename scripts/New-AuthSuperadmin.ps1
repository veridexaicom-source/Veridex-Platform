<#
.SYNOPSIS
    Creates (or reconciles) the auth-service platform superadmin, with its
    password, TOTP secret and recovery codes held in Bitwarden.

.DESCRIPTION
    Operator-run, break-glass. It looks before it changes anything:

      1. Pin the kubeconfig's current context and prove it is the netcup
         production cluster (re-checked before every later write).
      2. Read-only check of the database. Refuse if the email belongs to a
         user in any other tenant (login resolves an email across tenants),
         or if the System-tenant account is suspended, inactive or deleted:
         this script never reactivates or resurrects an account.
      3. Bitwarden: reuse the Login item 'Veridex Auth - Platform
         Superadmin', or create it with a new random password before the
         database is touched.
      4. New account: hash locally (cmd/hashpw) and insert it with the
         System-tenant 'superadmin' and 'tenant-admin' roles; only the hash
         reaches the cluster, over kubectl exec stdin.
         Existing account whose stored password no longer logs in: changed
         only with -ResetPassword, and never when MFA is on and the vault
         holds no TOTP secret. The SQL enforces the same conditions.
      5. MFA: enroll if needed (TOTP URI saved before confirming, recovery
         codes saved straight after, with retries). On every run, the vault's
         codes are compared with the service (enrollment time and codes
         remaining); missing or stale codes are regenerated and saved.
      6. Prove a fresh login needs, and passes, MFA.

    Safe to re-run. The password, TOTP secret and recovery codes are never
    printed, logged or passed as process arguments.

    Raw SQL bypasses auth-service's audit log (as seed-admin.sh does); this is
    the bootstrap path only. Record each run as a break-glass action.

.EXAMPLE
    .\scripts\New-AuthSuperadmin.ps1 -Email 'you@example.org'
#>
[CmdletBinding(SupportsShouldProcess)]
param(
    [Parameter(Mandatory)][string]$Email,
    [string]$Kubeconfig = (Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'),
    [ValidatePattern('^[A-Za-z0-9 .-]{1,64}\z')][string]$DisplayName = 'Platform Admin',
    [ValidateRange(1024, 65535)][int]$LocalPort = 18080,
    [switch]$ResetPassword,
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
$context = Connect-VxProductionCluster $Kubeconfig
Write-Host "Target: netcup production cluster (context '$context'), namespace veridex-auth. Account: $Email (System tenant)."
if (-not $PSCmdlet.ShouldProcess("$Email in production auth", 'Create or reconcile the platform superadmin')) { return }

function Get-SqlVars([string]$Hash = '$2a$12$' + ('.' * 53), [bool]$AllowMfa = $false) {
    # Every value is validated above (email, display name, hash regexes), and
    # psql's :'var' quotes it; nothing is pasted into SQL text.
    return @"
\set tenant_id '$tenantId'
\set admin_email '$Email'
\set admin_hash '$Hash'
\set admin_name '$DisplayName'
\set allow_mfa '$(if ($AllowMfa) { 't' } else { 'f' })'

"@
}

function Save-RecoveryCodes($Item, [string[]]$Codes, [string]$EnrolledAt) {
    <# Replaces any earlier codes block with one stamped with the enrollment it
       belongs to; three attempts, then a loud failure that says what to do. #>
    Set-VxField $Item 'notes' (Set-VxRecoveryCodeBlock -Notes (Get-VxField $Item 'notes') -Codes $Codes -EnrolledAt $EnrolledAt)
    for ($i = 1; $i -le 3; $i++) {
        try { return Set-VxBwItem -Item $Item -Bw $Bw } catch { if ($i -lt 3) { Start-Sleep -Seconds 2 } }
    }
    throw 'MFA is enrolled but its recovery codes could NOT be saved to Bitwarden. They are lost; re-run this script to generate and save new ones.'
}

$previousSession = $env:BW_SESSION
$unlocked = $false
try {
    # 2. Look first (read-only).
    $state = (Invoke-VxAuthSql -Sql ((Get-SqlVars) + @"
SELECT coalesce((SELECT u.status || ',' || (u.deleted_at IS NOT NULL)::text || ',' ||
                        coalesce((SELECT m.totp_enabled FROM user_mfa m WHERE m.user_id = u.id), false)::text || ',' ||
                        coalesce((SELECT string_agg(r.name || '@' || r.tenant_id, ';' ORDER BY r.name) FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = u.id), '')
                 FROM users u WHERE u.tenant_id = :'tenant_id' AND lower(u.email) = :'admin_email'), 'none'),
       (SELECT count(*) FROM users u WHERE lower(u.email) = :'admin_email' AND u.tenant_id <> :'tenant_id' AND u.deleted_at IS NULL);
"@)).Trim()
    if ($state -notmatch '^(none|[a-z_]+,(true|false),(true|false),[a-z0-9@;_-]*)\|([0-9]+)\z') { throw "Unexpected database state '$state'." }
    $account, $otherTenants = $state -split '\|'
    if ([int]$otherTenants -gt 0) {
        throw "'$Email' already belongs to a user in another tenant. Login resolves an email across tenants, so the superadmin needs an address no other user has."
    }
    $exists = $account -ne 'none'
    $dbMfa = $false
    if ($exists) {
        $status, $deleted, $mfaText, $roles = $account -split ','
        if ($deleted -eq 'true' -or $status -ne 'active') {
            throw "The System-tenant account for '$Email' is $(if ($deleted -eq 'true') { 'deleted' } else { $status }). This script never reactivates or resurrects an account; decide that deliberately."
        }
        if ($roles -ne "superadmin@$tenantId;tenant-admin@$tenantId") {
            throw "The System-tenant account for '$Email' has roles '$roles', not exactly superadmin + tenant-admin. Nothing changed; resolve that deliberately."
        }
        $dbMfa = $mfaText -eq 'true'
    }

    # 3. Credential custody.
    $unlocked = Open-VxBitwarden -Bw $Bw
    $folderId = Get-VxBwFolderId -Bw $Bw
    $item = Get-VxBwLoginItem -Name $itemName -Bw $Bw
    if ($item) {
        if ($item.login.username -cne $Email) {
            throw "Bitwarden item '$itemName' is for '$($item.login.username)', not '$Email'. Refusing to change it; resolve by hand."
        }
        Write-Host 'Bitwarden: existing item reused.'
    } else {
        if ($exists -and -not $ResetPassword) {
            throw "The account exists but Bitwarden holds no item for it. Re-run with -ResetPassword to give it a new password$(if ($dbMfa) { ' (its MFA must be reset first: the TOTP secret is not in the vault)' })."
        }
        if ($exists -and $dbMfa) {
            throw 'The account has MFA enrolled and the vault holds no TOTP secret; a new password alone would not restore access. Reset its MFA deliberately first.'
        }
        $notes = "auth-service platform superadmin (System tenant $tenantId), roles superadmin + tenant-admin. " +
            "Created $([DateTime]::UtcNow.ToString('yyyy-MM-dd')) by scripts/New-AuthSuperadmin.ps1."
        $item = New-VxBwLoginItem -Name $itemName -FolderId $folderId -Username $Email -Password (New-VxPassword) -Notes $notes -Reprompt -Bw $Bw
        Write-Host 'Bitwarden: new item created.'
    }
    $password = $item.login.password
    $totpSecret = if (Get-VxField $item.login 'totp') { Get-VxTotpSecretFromUri $item.login.totp } else { $null }

    Start-VxAuthPortForward -LocalPort $LocalPort
    $probe = if ($exists) { Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/token/create' -Body @{ email = $Email; password = $password } } else { $null }
    if ($probe -and $probe.Status -notin @(200, 401)) {
        throw "The login check answered $(Get-VxProblem $probe) (throttled or unavailable), which says nothing about the password. Nothing changed; retry later."
    }

    # 4. Create, or (only when asked) reset.
    if ($exists -and $probe.Status -eq 200) {
        Write-Host 'Account: exists and the Bitwarden password is current; not changed.'
    } else {
        if ($exists) {
            if (-not $ResetPassword) {
                throw "The account exists but the Bitwarden password does not log in (HTTP $($probe.Status)). Not changing it; re-run with -ResetPassword to set the Bitwarden password on it."
            }
            if ($dbMfa -and -not $totpSecret) {
                throw 'The account has MFA enrolled and the vault holds no TOTP secret; a new password alone would not restore access. Reset its MFA deliberately first.'
            }
        }
        $hash = (($password | & go -C $serviceDir run ./cmd/hashpw 2>$null) -join "`n").Trim()
        if ($LASTEXITCODE -ne 0 -or $hash -cnotmatch '^\$2[aby]\$12\$[./A-Za-z0-9]{53}\z') { throw 'Local password hashing failed.' }
        $write = if ($exists) { Get-VxSuperadminResetSql } else { Get-VxSuperadminCreateSql }
        $verify = @"
SELECT u.id,
       (SELECT string_agg(r.name || '@' || r.tenant_id, ',' ORDER BY r.name) FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = u.id),
       (u.password_hash = :'admin_hash')::text
FROM users u WHERE u.tenant_id = :'tenant_id' AND u.email = :'admin_email' AND u.deleted_at IS NULL AND u.status = 'active';
"@
        $result = (Invoke-VxAuthSql -Sql ((Get-SqlVars -Hash $hash -AllowMfa ([bool]$totpSecret)) + $write + $verify)).Trim()
        Remove-Variable hash, write
        $fields = $result -split '\|'
        $wantRoles = "superadmin@$tenantId,tenant-admin@$tenantId"
        if ($fields.Count -ne 3 -or $fields[2] -ne 'true') { throw "The account was not $(if ($exists) { 'reset' } else { 'created' }) (did it change meanwhile?): '$result'." }
        if ($fields[1] -ne $wantRoles) { throw "Unexpected roles on the account: '$($fields[1])'." }
        Write-Host "Account: $(if ($exists) { 'password reset' } else { 'created' }) (user $($fields[0]), roles superadmin + tenant-admin)."
        $probe = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/token/create' -Body @{ email = $Email; password = $password }
        if ($probe.Status -ne 200) { throw "Login after the change failed: $(Get-VxProblem $probe)" }
    }

    # 5. MFA.
    if (Get-VxField $probe.Json 'mfa_required') {
        if (-not $totpSecret) { throw 'MFA is enrolled but the Bitwarden item holds no TOTP secret.' }
        # Logging in with password + TOTP from the vault is itself the proof.
        $token = Connect-VxAuth -Port $LocalPort -Email $Email -Password $password -TotpSecret $totpSecret
        $status = Invoke-VxApi -Port $LocalPort -Method GET -Path '/v1/user/mfa/status' -AccessToken $token -TenantId $tenantId
        if ($status.Status -ne 200) { throw "MFA status check failed: $(Get-VxProblem $status)" }
        if (Test-VxRecoveryCodesCurrent (Get-VxRecoveryCodeBlock (Get-VxField $item 'notes')) $status.Json) {
            Write-Host 'MFA: enrolled; the recovery codes in Bitwarden are current.'
        } else {
            $regen = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/user/mfa/recovery-codes/regenerate' -AccessToken $token -TenantId $tenantId -Body @{ password = $password }
            if ($regen.Status -ne 200) { throw "Recovery code regeneration failed: $(Get-VxProblem $regen)" }
            $item = Save-RecoveryCodes $item (Get-VxRecoveryCodes $regen) (Get-VxEnrolledStamp $status.Json)
            Remove-Variable regen
            Write-Host 'MFA: the recovery codes in Bitwarden were missing or stale; new ones generated and saved (the old ones no longer work).'
        }
        Remove-Variable token, status
    } else {
        $token = Get-VxField $probe.Json 'access_token'
        if (-not $token) { throw "Login returned no token: $(Get-VxProblem $probe)" }
        $enroll = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/user/mfa/totp/enroll' -AccessToken $token -TenantId $tenantId
        $otpauth = Get-VxField $enroll.Json 'otpauth_url'
        if ($enroll.Status -notin @(200, 201) -or -not $otpauth) { throw "MFA enrollment failed: $(Get-VxProblem $enroll)" }
        # Save the new TOTP secret and drop any codes left from an earlier
        # enrollment in one write, so a later failed save can never leave dead
        # codes that look current.
        Set-VxField $item.login 'totp' $otpauth
        Set-VxField $item 'notes' (Set-VxRecoveryCodeBlock -Notes (Get-VxField $item 'notes'))
        $item = Set-VxBwItem -Item $item -Bw $Bw
        $totpSecret = Get-VxTotpSecretFromUri $item.login.totp
        Write-Host 'MFA: TOTP secret saved to Bitwarden.'

        $confirm = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/user/mfa/totp/confirm' -AccessToken $token -TenantId $tenantId -Body @{ code = (Get-VxTotpCode $totpSecret) }
        if ($confirm.Status -notin @(200, 201)) { throw "MFA confirmation failed: $(Get-VxProblem $confirm)" }
        $codes = try { Get-VxRecoveryCodes $confirm } catch { throw 'MFA is enrolled but the service returned no recovery codes; re-run this script to generate them.' }
        $status = Invoke-VxApi -Port $LocalPort -Method GET -Path '/v1/user/mfa/status' -AccessToken $token -TenantId $tenantId
        $stamp = if ($status.Status -eq 200) { Get-VxEnrolledStamp $status.Json } else { '' } # '' makes the next run regenerate
        $item = Save-RecoveryCodes $item $codes $stamp
        Remove-Variable confirm, token, codes, status
        Write-Host 'MFA: enrolled; recovery codes saved to Bitwarden.'
        Wait-VxNextTotpStep
        [void](Connect-VxAuth -Port $LocalPort -Email $Email -Password $password -TotpSecret $totpSecret)
    }

    # 6. Proof: password + TOTP from the vault logged in above; a password
    #    alone must now be met with an MFA challenge.
    $check = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/token/create' -Body @{ email = $Email; password = $password }
    if (-not ($check.Status -eq 200 -and (Get-VxField $check.Json 'mfa_required'))) {
        throw "A fresh login did not require MFA: $(Get-VxProblem $check)"
    }
    Write-Host 'Verified: password + TOTP from Bitwarden log in; MFA is required.'
}
finally {
    Stop-VxAuthPortForward
    if ($unlocked) { Close-VxBitwarden -Bw $Bw -PreviousSession $previousSession }
    Remove-Variable password, totpSecret, item, probe, check, enroll -ErrorAction SilentlyContinue
}
