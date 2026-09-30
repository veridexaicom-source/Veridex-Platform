<#
.SYNOPSIS
    Creates (or reconciles) the disposable unit-51 test fixtures in production
    auth: two test tenants, each with a tenant admin and two members, every
    credential held in Bitwarden.

.DESCRIPTION
    Gate-ledger O20 allows disposable, clearly labelled test tenants in
    production auth for unit 51's in-cluster tests. Everything created here is
    labelled 'unit51-test' plus a fixture id, uses example.com emails, and is
    removed by the unit-51 cleanup (not this script).

    Operator-run with the break-glass kubeconfig, but it writes only through
    auth-service's audited admin API, logged in as the platform superadmin
    (password + TOTP from Bitwarden). No SQL.

      1. Pin the production cluster; unlock Bitwarden; read the superadmin item.
      2. Port-forward to auth-service (listener owned by kubectl, JWKS proved)
         and log in as the superadmin with MFA.
      3. Tenants 'unit51-test-a-<id>' and 'unit51-test-b-<id>' (type test):
         reused if present, created if not. The fixture id is chosen on the
         first run and found again by the slug prefix afterwards.
      4. Users (per tenant: admin, member1, member2): the Bitwarden Login item
         is created BEFORE the account, so no password is ever unrecorded.
         The admin gets the platform's tenant-admin role. Every account's
         stored password must log in.

    Safe to re-run. It refuses rather than guess when the vault and the
    service disagree: an account whose Bitwarden item is missing, or whose
    stored password no longer logs in, cannot be repaired here (the API has
    no admin password reset); remove it with the cleanup and run again.

.EXAMPLE
    .\scripts\New-Unit51TestFixtures.ps1
#>
[CmdletBinding(SupportsShouldProcess, ConfirmImpact = 'High')]
param(
    [string]$Kubeconfig = (Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'),
    [ValidateRange(1024, 65535)][int]$LocalPort = 18080,
    [string]$Bw = 'bw'
)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'VeridexAuthOps.psm1') -Force

$superadminItem = 'Veridex Auth - Platform Superadmin'
$folderName = 'Veridex Auth - unit51-test'
$systemTenant = Get-VxSystemTenantId
$roles = @('admin', 'member1', 'member2')

if (-not (Get-Command 'kubectl' -ErrorAction SilentlyContinue)) { throw "'kubectl' is required on PATH." }
$context = Connect-VxProductionCluster $Kubeconfig
Write-Host "Target: netcup production cluster (context '$context'), namespace veridex-auth. Creates or reuses the unit-51 test fixtures (ledger O20)."
if (-not $PSCmdlet.ShouldProcess('unit-51 test fixtures in production auth', 'Create or reconcile')) { return }

function Test-Ok($Response, [int[]]$Codes) { $Response -and $Response.Status -in $Codes }

$previousSession = $env:BW_SESSION
$unlocked = $false
try {
    # 1. Superadmin credentials.
    $unlocked = Open-VxBitwarden -Bw $Bw
    $admin = Get-VxBwLoginItem -Name $superadminItem -Bw $Bw
    if (-not $admin -or -not (Get-VxField $admin.login 'totp')) {
        throw "Bitwarden holds no '$superadminItem' item with a TOTP secret; run New-AuthSuperadmin.ps1 first."
    }
    $folderId = Get-VxBwFolderId -Name $folderName -Bw $Bw

    # 2. Admin session.
    Start-VxAuthPortForward -LocalPort $LocalPort
    $token = Connect-VxAuth -Port $LocalPort -Email $admin.login.username -Password $admin.login.password -TotpSecret (Get-VxTotpSecretFromUri $admin.login.totp)
    function Api([string]$Method, [string]$Path, $Body) {
        if ($null -eq $Body) { return Invoke-VxApi -Port $LocalPort -Method $Method -Path $Path -AccessToken $token }
        return Invoke-VxApi -Port $LocalPort -Method $Method -Path $Path -AccessToken $token -Body $Body
    }

    $roleList = Api GET '/v1/admin/roles'
    $tenantAdminRole = @(Get-VxField $roleList 'Json') | ForEach-Object { $_ } | Where-Object { (Get-VxField $_ 'name') -eq 'tenant-admin' -and (Get-VxField $_ 'tenant_id') -eq $systemTenant }
    if (-not (Test-Ok $roleList 200) -or @($tenantAdminRole).Count -ne 1) { throw "Could not find the System-tenant 'tenant-admin' role: $(Get-VxProblem $roleList)" }
    $tenantAdminRoleId = $tenantAdminRole.id

    # 3. Tenants. The fixture id is taken from whichever tenant already exists.
    $tenantList = Api GET '/v1/admin/tenants'
    if (-not (Test-Ok $tenantList 200)) { throw "Could not list tenants: $(Get-VxProblem $tenantList)" }
    $existing = @($tenantList.Json | ForEach-Object { $_ } | Where-Object { (Get-VxField $_ 'slug') -match '^unit51-test-[ab]-[0-9a-f]{8}\z' })
    $ids = @($existing | ForEach-Object { ($_.slug -split '-')[-1] } | Sort-Object -Unique)
    if ($ids.Count -gt 1) { throw "More than one unit-51 fixture set exists ($($ids -join ', ')); remove the extra with the cleanup first." }
    $fixtureId = if ($ids.Count -eq 1) { $ids[0] } else { [guid]::NewGuid().ToString('N').Substring(0, 8) }

    $tenants = [ordered]@{}
    foreach ($letter in 'a', 'b') {
        $slug = "unit51-test-$letter-$fixtureId"
        $t = @($existing | Where-Object { $_.slug -eq $slug })
        if ($t.Count -eq 1) {
            if ((Get-VxField $t[0] 'deleted_at') -or (Get-VxField $t[0] 'status') -ne 'active' -or (Get-VxField $t[0] 'type') -ne 'test') {
                throw "Tenant '$slug' exists but is not an active test tenant (status $($t[0].status), type $($t[0].type)); resolve it with the cleanup."
            }
            $tenants[$letter] = $t[0]
            Write-Host "Tenant $slug`: reused ($($t[0].id))."
        } else {
            $created = Api POST '/v1/admin/tenants' @{ name = "unit51-test $($letter.ToUpperInvariant()) ($fixtureId) - disposable, ledger O20"; slug = $slug; type = 'test' }
            if (-not (Test-Ok $created 200, 201) -or -not (Get-VxField $created.Json 'id')) { throw "Could not create tenant '$slug': $(Get-VxProblem $created)" }
            $tenants[$letter] = $created.Json
            Write-Host "Tenant $slug`: created ($($created.Json.id))."
        }
    }

    # 4. Users.
    $summary = foreach ($letter in $tenants.Keys) {
        $tenant = $tenants[$letter]
        $listed = Api GET "/v1/admin/users?tenant_id=$($tenant.id)&limit=100"
        if (-not (Test-Ok $listed 200)) { throw "Could not list users of $($tenant.slug): $(Get-VxProblem $listed)" }
        $tenantUsers = @(Get-VxField $listed.Json 'data') | ForEach-Object { $_ } | Where-Object { $_ }

        foreach ($role in $roles) {
            $email = "unit51-$letter-$role-$fixtureId@example.com"
            $itemName = "unit51-test $letter $role ($fixtureId)"
            $user = @($tenantUsers | Where-Object { (Get-VxField $_ 'email') -eq $email })
            $item = Get-VxBwLoginItem -Name $itemName -Bw $Bw

            if ($user.Count -eq 1 -and -not $item) {
                throw "$email exists but Bitwarden holds no '$itemName' item, and the API cannot reset its password. Remove it with the unit-51 cleanup, then re-run."
            }
            if ($item -and $item.login.username -cne $email) { throw "Bitwarden item '$itemName' is for '$($item.login.username)', not '$email'." }
            if (-not $item) {
                $notes = "Disposable unit-51 test account (gate ledger O20): tenant $($tenant.slug) ($($tenant.id)), role $role. " +
                    "Created $([DateTime]::UtcNow.ToString('yyyy-MM-dd')) by scripts/New-Unit51TestFixtures.ps1; removed by the unit-51 cleanup."
                $item = New-VxBwLoginItem -Name $itemName -FolderId $folderId -Username $email -Password (New-VxPassword) -Notes $notes -Bw $Bw
            }
            if ($user.Count -eq 0) {
                $created = Api POST '/v1/admin/users' @{ tenant_id = $tenant.id; email = $email; password = $item.login.password; display_name = "unit51-test $letter $role" }
                if (-not (Test-Ok $created 200, 201) -or -not (Get-VxField $created.Json 'id')) { throw "Could not create $email`: $(Get-VxProblem $created)" }
                $userId = $created.Json.id
                $action = 'created'
            } else {
                if ((Get-VxField $user[0] 'status') -ne 'active' -or (Get-VxField $user[0] 'deleted_at')) { throw "$email exists but is not active; resolve it with the cleanup." }
                $userId = $user[0].id
                $action = 'reused'
            }
            if ($role -eq 'admin') {
                $assign = Api POST "/v1/admin/users/$userId/roles" @{ role_id = $tenantAdminRoleId }
                if (-not (Test-Ok $assign 200, 201, 204)) { throw "Could not make $email a tenant admin: $(Get-VxProblem $assign)" }
            }
            $login = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/token/create' -Body @{ email = $email; password = $item.login.password }
            if (-not (Test-Ok $login 200) -or -not (Get-VxField $login.Json 'access_token')) {
                throw "$email does not log in with its Bitwarden password: $(Get-VxProblem $login). Remove it with the unit-51 cleanup, then re-run."
            }
            [pscustomobject]@{ Tenant = $tenant.slug; Role = $role; Email = $email; User = $userId; Account = $action }
        }
    }
    $summary | Format-Table -AutoSize | Out-String | Write-Host
    Write-Host "Verified: all $(@($summary).Count) fixture accounts log in with their Bitwarden passwords. Items are in folder '$folderName'."
}
finally {
    Stop-VxAuthPortForward
    if ($unlocked) { Close-VxBitwarden -Bw $Bw -PreviousSession $previousSession }
    Remove-Variable token, admin, item, login -ErrorAction SilentlyContinue
}
