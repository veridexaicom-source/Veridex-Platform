"""Usage: python test_capture_verdicts.py capture-gate22-readonly.sh <runtime dir>

Attacks capture-gate22-readonly.sh's verdicts with the Tier 2 reviewer's
scenarios. Verdicts are read with shlex, exactly as bash would parse them,
and run through the same grep()/none() wrapper emit() uses."""
import os, re, shlex, subprocess, sys, tempfile

script, runtime = sys.argv[1], sys.argv[2]
text = open(script, encoding="utf-8").read()
wrapper = re.search(r'bash -c "(grep\(\) \{.*?); \$verdict"', text).group(1)
wrapper = wrapper.replace('\\"', '"').replace("\\$", "$")

def verdict(check):
    # The emit call spans lines joined by "\\\n"; the verdict is argument 5.
    m = re.search(r"^emit " + check + r" .*?(?=^\s*$|^emit )", text, re.S | re.M)
    return shlex.split(m.group(0).replace("\\\n", " "))[5]

def body(name):
    lines = open(os.path.join(runtime, name), encoding="utf-8").read().split("\n")
    return "\n".join(lines[16:])

def run(v, out):
    with tempfile.NamedTemporaryFile("w", delete=False, suffix=".txt") as f:
        f.write(out + "\n")
    try:
        # Git Bash, by path: on Windows a bare "bash" may be WSL's.
        bash = os.environ.get("GIT_BASH", "C:/Program Files/Git/bin/bash.exe")
        r = subprocess.run([bash, "-c", "B=" + shlex.quote(f.name.replace("\\", "/")) + "; " + wrapper + "; " + v])
        return "PASS" if r.returncode == 0 else "FAIL"
    finally:
        os.unlink(f.name)

c1, c3, c4 = verdict("G22-C1"), verdict("G22-C3"), verdict("G22-C4")
assert "none" in c1 and "none" in c3, "negations must use none"
cases = [
    ("C1 real output", c1, body("g22-c1.txt"), "PASS"),
    ("C1 forbidden + scanned 0", c1, "Error from server (Forbidden): pods is forbidden\nscanned 0 workload objects", "FAIL"),
    ("C1 forbidden, scanned 214", c1, "Error from server (Forbidden): x\nStatefulSet/veridex-object/minio minio MINIO_KMS_SECRET_KEY secretKeyRef=minio-kms-key\nscanned 214 workload objects", "FAIL"),
    ("C1 literal key present", c1, "StatefulSet/veridex-object/minio minio MINIO_KMS_SECRET_KEY secretKeyRef=minio-kms-key\nPod/x/y c MINIO_KMS_SECRET_KEY LITERAL\nscanned 214 workload objects", "FAIL"),
    ("C1 scanned 5, no minio ref", c1, "scanned 5 workload objects", "FAIL"),
    ("C3 real output", c3, body("g22-c3.txt"), "PASS"),
    ("C3 C2 FAIL, 2 buckets", c3, "result: FAIL\nobject versions inventoried: 10\n  a: 5 plaintext, 0 under veridex-object-key-1, 0 other\n  b: 2 plaintext, 0 under veridex-object-key-1, 3 other", "FAIL"),
    ("C3 PASS header, 3 other", c3, "result: PASS\nobject versions inventoried: 10\n  b: 2 plaintext, 0 under veridex-object-key-1, 3 other", "FAIL"),
    ("C4 real output", c4, body("g22-c4.txt"), "PASS"),
    ("C4 sts OutOfSync", c4, body("g22-c4.txt").replace("StatefulSet/minio Synced", "StatefulSet/minio OutOfSync"), "FAIL"),
    ("C4 app Degraded", c4, body("g22-c4.txt").replace("Synced Healthy", "Synced Degraded", 1), "FAIL"),
    ("none() on grep error", "none -qE '(' ", "anything", "FAIL"),
]
bad = 0
for name, v, out, want in cases:
    got = run(v, out)
    bad += got != want
    print(f"{'ok ' if got == want else 'BAD'} {name:30} got {got}, want {want}")
sys.exit(bad)
