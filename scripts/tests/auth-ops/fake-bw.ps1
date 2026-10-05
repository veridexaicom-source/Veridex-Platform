# Test double for the Bitwarden CLI, used only by Test-AuthSuperadminE2E.ps1.
# Items live in $env:FAKE_BW_STORE (JSON). Every call's arguments are appended
# to $env:FAKE_ARGLOG so the test can prove no secret was passed as an argument.
# Attack switches:
#   $env:FAKE_SWITCH_KUBECONFIG  unlock rewrites that kubeconfig's current context to
#                                'evil-ctx' (a context switch in the middle of a run)
#   $env:FAKE_BW_FAIL_EDIT_MATCH  an edit whose notes contain this text fails, as many times
#   $env:FAKE_BW_FAIL_EDIT_FILE   as the number held in this file (default: every time)
$ErrorActionPreference = 'Stop'
Add-Content -LiteralPath $env:FAKE_ARGLOG -Value ("bw " + ($args -join ' '))
$store = if (Test-Path $env:FAKE_BW_STORE) { Get-Content -Raw $env:FAKE_BW_STORE | ConvertFrom-Json } else { [pscustomobject]@{ locked = $true; folders = @(); items = @() } }
function Save { $store | ConvertTo-Json -Depth 20 | Set-Content -LiteralPath $env:FAKE_BW_STORE }
function ReadEncoded {
    $b64 = [Console]::In.ReadToEnd().Trim()
    return [System.Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($b64)) | ConvertFrom-Json
}
function StripNulls($o) {
    # The real bw CLI leaves empty fields out of the JSON it returns (an item
    # without TOTP has no login.totp); found on the first production run.
    if ($o -is [System.Management.Automation.PSCustomObject]) {
        foreach ($p in @($o.PSObject.Properties)) {
            if ($null -eq $p.Value) { $o.PSObject.Properties.Remove($p.Name) } else { [void](StripNulls $p.Value) }
        }
    } elseif ($o -is [array]) { foreach ($x in $o) { [void](StripNulls $x) } }
    return $o
}
function RequireSession { if ($env:BW_SESSION -ne 'fake-session') { [Console]::Error.WriteLine('You are not logged in or vault is locked.'); exit 1 } }

switch ($args[0]) {
    'status' { @{ status = $(if ($store.locked) { 'locked' } else { 'unlocked' }) } | ConvertTo-Json -Compress }
    'unlock' {
        if ($env:FAKE_SWITCH_KUBECONFIG) { Set-Content -LiteralPath $env:FAKE_SWITCH_KUBECONFIG 'evil-ctx' }
        $store.locked = $false; Save; 'fake-session'
    }
    'lock' { $store.locked = $true; Save; 'Your vault is locked.' }
    'sync' { RequireSession }
    'list' {
        RequireSession
        $search = $args[$args.IndexOf('--search') + 1]
        $source = if ($args[1] -eq 'folders') { $store.folders } else { $store.items }
        ConvertTo-Json -Depth 20 -Compress -InputObject @($source | Where-Object { $_.name -like "*$search*" })
    }
    'create' {
        RequireSession
        $obj = StripNulls (ReadEncoded)
        $obj | Add-Member -NotePropertyName id -NotePropertyValue ([guid]::NewGuid().ToString()) -Force
        if ($args[1] -eq 'folder') { $store.folders = @($store.folders) + $obj } else { $store.items = @($store.items) + $obj }
        Save; $obj | ConvertTo-Json -Depth 20 -Compress
    }
    'edit' {
        RequireSession
        $id = $args[2]; $obj = StripNulls (ReadEncoded)
        if ($obj.id -ne $id) { [Console]::Error.WriteLine('id mismatch'); exit 1 }
        if ($env:FAKE_BW_FAIL_EDIT_MATCH -and [string]$obj.notes -like "*$($env:FAKE_BW_FAIL_EDIT_MATCH)*") {
            $left = if ($env:FAKE_BW_FAIL_EDIT_FILE -and (Test-Path $env:FAKE_BW_FAIL_EDIT_FILE)) { [int](Get-Content $env:FAKE_BW_FAIL_EDIT_FILE) } else { [int]::MaxValue }
            if ($left -gt 0) {
                if ($env:FAKE_BW_FAIL_EDIT_FILE) { Set-Content $env:FAKE_BW_FAIL_EDIT_FILE ($left - 1) }
                [Console]::Error.WriteLine('fake bw: simulated edit failure'); exit 1
            }
        }
        $store.items = @($store.items | Where-Object { $_.id -ne $id }) + $obj
        Save; $obj | ConvertTo-Json -Depth 20 -Compress
    }
    'delete' {
        # bw delete item <id> moves the item to the trash (no --permanent), like the real CLI.
        RequireSession
        if ($args[1] -ne 'item' -or $args -contains '--permanent') { [Console]::Error.WriteLine('fake bw: only a trash delete of an item is supported'); exit 2 }
        $id = $args[2]
        $hit = @($store.items | Where-Object { $_.id -eq $id })
        if ($hit.Count -ne 1) { [Console]::Error.WriteLine('Not found.'); exit 1 }
        $store.items = @($store.items | Where-Object { $_.id -ne $id })
        if (-not $store.PSObject.Properties['trash']) { $store | Add-Member -NotePropertyName trash -NotePropertyValue @() }
        $store.trash = @($store.trash) + $hit
        Save
    }
    default { [Console]::Error.WriteLine("fake bw: unsupported '$($args -join ' ')'"); exit 2 }
}
