# Test double for kubectl, used only by Test-AuthSuperadminE2E.ps1:
#   config current-context    -> fake-ctx
#   get namespace kube-system -> $env:FAKE_CLUSTER_UID
#   get cluster ... auth      -> auth-1
#   exec -i ... -- psql ...   -> stdin piped to psql in the $env:FAKE_PG_CONTAINER database
#   port-forward ... L:8080   -> TCP relay 127.0.0.1:L -> 127.0.0.1:$env:FAKE_AUTH_PORT
# Arguments are appended to $env:FAKE_ARGLOG.
$ErrorActionPreference = 'Stop'
Add-Content -LiteralPath $env:FAKE_ARGLOG -Value ("kubectl " + ($args -join ' '))
$a = $args -join ' '

if ($a -match 'config current-context') { 'fake-ctx'; exit 0 }
if ($a -match 'get namespace kube-system') { $env:FAKE_CLUSTER_UID; exit 0 }
if ($a -match 'get cluster\.postgresql\.cnpg\.io auth') { 'auth-1'; exit 0 }
if ($a -match ' exec -i .* -- psql ') {
    $sql = [Console]::In.ReadToEnd()
    $sql | docker exec -i $env:FAKE_PG_CONTAINER psql -U postgres -d $env:FAKE_PG_DB -X -q -t -A -v ON_ERROR_STOP=1
    exit $LASTEXITCODE
}
if ($a -match 'port-forward .* (\d+):8080') {
    $listener = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, [int]$Matches[1])
    $listener.Start()
    while ($true) {
        $client = $listener.AcceptTcpClient()
        $upstream = [System.Net.Sockets.TcpClient]::new('127.0.0.1', [int]$env:FAKE_AUTH_PORT)
        $c = $client.GetStream(); $u = $upstream.GetStream()
        # Both directions run in the background so a kept-alive connection
        # never blocks the next accept. Test-only: sockets close with the process.
        [void]$c.CopyToAsync($u); [void]$u.CopyToAsync($c)
    }
}
[Console]::Error.WriteLine("fake kubectl: unsupported '$a'"); exit 2
