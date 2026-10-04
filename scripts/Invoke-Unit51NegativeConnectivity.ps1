<#
.SYNOPSIS
    Unit 51 exit-gate item 6: negative-connectivity probes, with the output saved.

.DESCRIPTION
    Creates four short-lived probe pods in veridex-auth, one per target, and records
    whether each connection is dropped. A probe pod carries no label the
    NetworkPolicies allow, so default-deny must drop it. This is a cluster WRITE
    (four pods, each deleted afterwards): run it with the break-glass kubeconfig,
    after the owner has authorized it.

    Pass rule per probe: curl exit 28 (timeout). Exit 28 means the name resolved and
    the packets were dropped. Exit 6 (cannot resolve) or 7 (refused) would mean the
    probe tested something else, so they FAIL rather than count as denied.

    Targets: auth-service:8080, auth-redis:6379, auth-rw:5432 and 1.1.1.1:443 (egress).

    Run from the repository root:
        $env:KUBECONFIG = "$env:USERPROFILE\.kube\veridex-netcup-breakglass.yaml"
        .\scripts\Invoke-Unit51NegativeConnectivity.ps1
        Remove-Item Env:KUBECONFIG
    The report goes to docs/evidence/unit-51/item6-negative-connectivity-<UTC>.txt.
#>
[CmdletBinding()]
param(
    [string]$Namespace = 'veridex-auth',
    [string]$ProbeImage = 'curlimages/curl@sha256:8addc281f0ea517409209f76832b6ddc2cabc3264feb1ebbec2a2521ffad24e4',
    [string]$OutDir = 'docs/evidence/unit-51'
)
$ErrorActionPreference = 'Stop'

$targets = @(
    @{ Name = 'auth-service'; Url = "http://auth-service.$Namespace.svc:8080/healthz" },
    @{ Name = 'auth-redis';   Url = "telnet://auth-redis.$Namespace.svc:6379" },
    @{ Name = 'auth-rw';      Url = "telnet://auth-rw.$Namespace.svc:5432" },
    @{ Name = 'egress';       Url = 'https://1.1.1.1:443/' }
)

$uid = (kubectl get namespace kube-system -o jsonpath='{.metadata.uid}')
$stamp = (Get-Date).ToUniversalTime().ToString('yyyyMMddTHHmmssZ')
$lines = @(
    'gate: unit-51', 'check: item 6 negative connectivity',
    "captured_utc: $stamp", "target_identity: kube-system namespace UID $uid",
    'captured_by: owner (break-glass), script scripts/Invoke-Unit51NegativeConnectivity.ps1',
    "probe_image: $ProbeImage", 'proof_class: live', ''
)
$allDenied = $true

foreach ($t in $targets) {
    $pod = "unit51-probe-$($t.Name)-$([guid]::NewGuid().ToString('N').Substring(0, 6))"
    $manifest = @"
apiVersion: v1
kind: Pod
metadata:
  name: $pod
  namespace: $Namespace
  labels:
    veridex.io/purpose: unit51-negative-probe
spec:
  restartPolicy: Never
  automountServiceAccountToken: false
  securityContext:
    runAsNonRoot: true
    runAsUser: 65532
    seccompProfile:
      type: RuntimeDefault
  containers:
    - name: probe
      image: $ProbeImage
      command: ["curl", "-sS", "-m", "8", "-o", "/dev/null", "$($t.Url)"]
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities:
          drop: ["ALL"]
      resources:
        requests: { cpu: 10m, memory: 16Mi }
        limits: { cpu: 100m, memory: 64Mi }
"@
    $exit = 'unknown'; $log = ''
    try {
        $manifest | kubectl apply -f - | Out-Null
        $deadline = (Get-Date).AddSeconds(90)
        do {
            Start-Sleep -Seconds 2
            $phase = kubectl -n $Namespace get pod $pod -o jsonpath='{.status.phase}'
        } while ($phase -notin 'Succeeded', 'Failed' -and (Get-Date) -lt $deadline)
        $exit = kubectl -n $Namespace get pod $pod -o jsonpath='{.status.containerStatuses[0].state.terminated.exitCode}'
        $log = (kubectl -n $Namespace logs $pod 2>&1 | Out-String).Trim() -replace '\s+', ' '
    }
    finally {
        kubectl -n $Namespace delete pod $pod --ignore-not-found --wait=false | Out-Null
    }
    $ok = ($exit -eq '28')
    if (-not $ok) { $allDenied = $false }
    $lines += "{0}  {1}  {2}  curl exit {3} (want 28)  {4}" -f ($(if ($ok) { 'PASS' } else { 'FAIL' })), $pod, $t.Url, $exit, $log
}

$lines += ''
$lines += "result: $(if ($allDenied) { 'PASS' } else { 'FAIL' })"
$lines += 'limitations: a timeout shows the packets were dropped; it does not name which policy dropped them.'
$out = Join-Path $OutDir "item6-negative-connectivity-$stamp.txt"
Set-Content -Path $out -Value $lines -Encoding utf8
$lines | Write-Host
Write-Host "wrote $out"
if (-not $allDenied) { exit 1 }
