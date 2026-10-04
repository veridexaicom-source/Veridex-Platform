# Test double for kubectl, used only by Test-AuthSuperadminE2E.ps1:
#   config current-context    -> the kubeconfig file's content (its "current context")
#   get namespace kube-system -> $env:FAKE_CLUSTER_UID for context 'fake-ctx', another UID
#                                for any other context; --context wins over the file
#   get cluster ... auth      -> auth-1
#   exec -i ... -- psql ...   -> stdin piped to psql in the $env:FAKE_PG_CONTAINER database
#   port-forward ... L:8080   -> TCP relay 127.0.0.1:L -> 127.0.0.1:$env:FAKE_AUTH_PORT, or per
#                                $env:FAKE_PF_MODE: 'impostor' (a detached process that is NOT
#                                this one's child owns the port and relays to the real service,
#                                so its JWKS is genuine) or 'emptyjwks' (answers 200 {"keys":[]})
#   relay-serve L A           -> internal: the impostor's relay
# Arguments are appended to $env:FAKE_ARGLOG.
$ErrorActionPreference = 'Stop'
if ($env:FAKE_ARGLOG) { Add-Content -LiteralPath $env:FAKE_ARGLOG -Value ("kubectl " + ($args -join ' ')) }
$a = $args -join ' '

function Relay([int]$Listen, [int]$Upstream) {
    $listener = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, $Listen)
    $listener.Start()
    while ($true) {
        $client = $listener.AcceptTcpClient()
        $up = [System.Net.Sockets.TcpClient]::new('127.0.0.1', $Upstream)
        $c = $client.GetStream(); $u = $up.GetStream()
        # Both directions in the background so a kept-alive connection never
        # blocks the next accept. Test-only: sockets close with the process.
        [void]$c.CopyToAsync($u); [void]$u.CopyToAsync($c)
    }
}

if ($args[0] -eq 'relay-serve') { Relay ([int]$args[1]) ([int]$args[2]) }

$kubeconfig = $args[[array]::IndexOf($args, '--kubeconfig') + 1]
$ctxIndex = [array]::IndexOf($args, '--context')
$context = if ($ctxIndex -ge 0) { $args[$ctxIndex + 1] } else { (Get-Content -Raw -LiteralPath $kubeconfig).Trim() }

if ($a -match 'config current-context') { (Get-Content -Raw -LiteralPath $kubeconfig).Trim(); exit 0 }
if ($a -match 'get namespace kube-system') {
    if ($context -eq 'fake-ctx') { $env:FAKE_CLUSTER_UID } else { 'ffffffff-0000-0000-0000-00000000e7c1' }
    exit 0
}
if ($a -match 'get cluster\.postgresql\.cnpg\.io auth') { 'auth-1'; exit 0 }
# Probe pod (Invoke-Unit51InClusterTests T7). There is no real network here,
# so the pod behaves like a blocked curl: phase Failed, exit 28, code 000.
# This proves the plumbing only; the policy itself is proven in-cluster.
if ($a -match ' apply -f -') { [void][Console]::In.ReadToEnd(); 'pod/unit51-probe configured'; exit 0 }
if ($a -match 'get pod unit51-probe-\S+ -o jsonpath=\{\.status\.phase\}') { 'Failed'; exit 0 }
if ($a -match 'get pod unit51-probe-\S+ -o jsonpath=\{\.status\.containerStatuses') { '28'; exit 0 }
if ($a -match ' logs unit51-probe-') { '000'; exit 0 }
if ($a -match ' delete pod unit51-probe-') { 'pod deleted'; exit 0 }
if ($a -match ' exec -i .* -- psql ') {
    $sql = [Console]::In.ReadToEnd()
    # Fault injection (T16 tests), counted per psql call in FAKE_PSQL_COUNTER:
    #   FAKE_PSQL_SKIP_CALLS="2,3"  those calls fail WITHOUT running the SQL (the write never lands);
    #   FAKE_PSQL_FAIL_CALLS="1"    those calls run the SQL and then report failure (the write lands
    #                               and the client is told it failed, the worst case).
    $n = 0
    if ($env:FAKE_PSQL_COUNTER -and ($env:FAKE_PSQL_SKIP_CALLS -or $env:FAKE_PSQL_FAIL_CALLS)) {
        $prev = 0; if (Test-Path $env:FAKE_PSQL_COUNTER) { $prev = [int](Get-Content -Raw $env:FAKE_PSQL_COUNTER) }
        $n = $prev + 1
        Set-Content -NoNewline -Path $env:FAKE_PSQL_COUNTER -Value $n
        if (($env:FAKE_PSQL_SKIP_CALLS -split ',') -contains "$n") { exit 1 }
    }
    $sql | docker exec -i $env:FAKE_PG_CONTAINER psql -U postgres -d $env:FAKE_PG_DB -X -q -t -A -v ON_ERROR_STOP=1
    $code = $LASTEXITCODE
    if ($n -and ($env:FAKE_PSQL_FAIL_CALLS -split ',') -contains "$n") { $code = 1 }
    exit $code
}
if ($a -match 'port-forward .* (\d+):8080') {
    $port = [int]$Matches[1]
    switch ($env:FAKE_PF_MODE) {
        'impostor' {
            # Win32_Process.Create: the new process's parent is the WMI host,
            # not this process, exactly like an unrelated program on the port.
            [void](Invoke-CimMethod -ClassName Win32_Process -MethodName Create -Arguments @{
                CommandLine = "pwsh -NoProfile -File `"$PSCommandPath`" relay-serve $port $env:FAKE_AUTH_PORT" })
            while ($true) { Start-Sleep -Seconds 60 }
        }
        'emptyjwks' {
            $listener = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, $port); $listener.Start()
            while ($true) {
                $c = $listener.AcceptTcpClient(); $st = $c.GetStream(); $r = [System.IO.StreamReader]::new($st)
                while (($line = $r.ReadLine()) -ne '' -and $null -ne $line) { }
                $body = '{"keys":[]}'
                $resp = "HTTP/1.1 200 OK`r`nContent-Type: application/jwk-set+json`r`nContent-Length: $($body.Length)`r`nConnection: close`r`n`r`n$body"
                $bytes = [System.Text.Encoding]::ASCII.GetBytes($resp); $st.Write($bytes, 0, $bytes.Length); $st.Flush(); $c.Close()
            }
        }
        default { Relay $port ([int]$env:FAKE_AUTH_PORT) }
    }
}
[Console]::Error.WriteLine("fake kubectl: unsupported '$a'"); exit 2
