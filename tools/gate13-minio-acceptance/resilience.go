package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// stoppedPod records which instance G13-C4 hard-stopped, so G13-C5 verifies
// the recovery of that same instance rather than whichever pod it finds.
var stoppedPod string

// checkHardStopDuringIO is G13-C4: "hard-stop one instance during I/O;
// read/write continues".
//
// DESTRUCTIVE. It deletes a running MinIO pod with grace period 0 while a
// writer is mid-flight. Grace period 0 matters: a graceful delete lets MinIO
// finish in-flight requests and shut down cleanly, which tests an orderly
// rollout, not the node-loss case the gate is about.
//
// The claim under test is availability, not durability: with four drives in
// one erasure set the loss of one drive must not stop reads or writes.
func checkHardStopDuringIO(ctx context.Context, r *runner) result {
	res := result{Command: r.targetIdentity}

	if err := r.ensureBucket(ctx); err != nil {
		return res.fail("%v", err)
	}

	pods, err := r.minioPods(ctx)
	if err != nil {
		return res.fail("%v", err)
	}
	if len(pods) != 4 {
		return res.fail("expected 4 pods before the failure injection, found %d", len(pods))
	}

	// Stop the last ordinal: with Parallel pod management no ordinal is
	// special, and naming it explicitly keeps the evidence unambiguous.
	victim := pods[len(pods)-1]
	stoppedPod = victim.Name
	res.logf("target: pod %s on node %s", victim.Name, victim.Spec.NodeName)

	// A writer runs continuously across the kill. Its failures are counted,
	// not fatal: a handful of in-flight requests may legitimately fail at the
	// moment the drive disappears. What must not happen is that writes stop
	// succeeding afterwards.
	ioCtx, stopIO := context.WithCancel(ctx)
	defer stopIO()

	var (
		mu            sync.Mutex
		okBefore      int
		okAfter       int
		errsDuring    int
		killed        time.Time
		fixtures      []objectFixture
		writerStopped = make(chan struct{})
	)

	go func() {
		defer close(writerStopped)
		for i := 0; ; i++ {
			select {
			case <-ioCtx.Done():
				return
			default:
			}
			key := r.key(fmt.Sprintf("g13-c4/during-io-%04d", i))
			f, err := putVerified(ioCtx, r, key, 256<<10)
			mu.Lock()
			switch {
			case err != nil:
				errsDuring++
			case killed.IsZero():
				okBefore++
				fixtures = append(fixtures, f)
			default:
				okAfter++
				fixtures = append(fixtures, f)
			}
			mu.Unlock()
			if err != nil {
				// Back off briefly so a hard failure does not spin.
				time.Sleep(250 * time.Millisecond)
			}
		}
	}()

	// Let the writer establish a baseline before anything is killed.
	time.Sleep(5 * time.Second)
	mu.Lock()
	baseline := okBefore
	mu.Unlock()
	if baseline == 0 {
		stopIO()
		<-writerStopped
		return res.fail("no write succeeded before the failure injection: the set was not healthy to begin with")
	}
	res.logf("baseline: %d objects written before the kill", baseline)

	grace := int64(0)
	if err := r.kube.CoreV1().Pods(r.cfg.namespace).Delete(ctx, victim.Name, metav1.DeleteOptions{
		GracePeriodSeconds: &grace,
	}); err != nil {
		stopIO()
		<-writerStopped
		return res.fail("delete pod %s: %v", victim.Name, err)
	}
	mu.Lock()
	killed = time.Now()
	mu.Unlock()
	res.logf("hard-stopped %s at %s (grace period 0)", victim.Name, killed.UTC().Format(time.RFC3339))

	// Keep writing into the degraded set.
	time.Sleep(30 * time.Second)
	stopIO()
	<-writerStopped

	mu.Lock()
	gotAfter, gotErrs := okAfter, errsDuring
	written = append(written, fixtures...)
	mu.Unlock()

	if gotAfter == 0 {
		return res.fail("no write succeeded in the 30s after one instance was hard-stopped: the service did not remain available (stop condition: unavailable service after one failure)")
	}
	res.logf("writes continued while degraded: %d succeeded after the kill, %d requests errored in total", gotAfter, gotErrs)

	// Reads must also continue. Verify an object written before the kill,
	// which the surviving drives have to reconstruct.
	if len(fixtures) > 0 {
		if err := verifyObject(ctx, r, fixtures[0]); err != nil {
			return res.fail("read of an object written before the kill failed while degraded: %v", err)
		}
		res.logf("read back %s while degraded, sha256 matches", fixtures[0].key)
	}

	res.Limitations = "Deleting the pod removes the MinIO process, not the node and not the drive: the data on that node's path survives and the same local PV rebinds. This is instance loss, not disk loss. Whole-node failure is Gate 29's drill."
	return res.pass()
}

// checkRestoreAndHeal is G13-C5: "restore; heal completes".
func checkRestoreAndHeal(ctx context.Context, r *runner) result {
	res := result{Command: r.targetIdentity}

	if stoppedPod == "" {
		res.Result = "BLOCKED"
		res.Limitations = "G13-C4 did not run in this invocation, so no instance was stopped and there is nothing to prove recovered. Run G13-C4 and G13-C5 in the same run."
		res.logf("BLOCKED: no stopped instance recorded")
		return res
	}

	// The StatefulSet controller recreates the pod under the same name and
	// rebinds the same local PV, because the PV is pinned to that node.
	deadline := time.Now().Add(10 * time.Minute)
	var lastPhase string
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return res.fail("cancelled while waiting for %s to return: %v", stoppedPod, ctx.Err())
		case <-time.After(10 * time.Second):
		}

		pods, err := r.minioPods(ctx)
		if err != nil {
			return res.fail("%v", err)
		}
		ready := 0
		for _, p := range pods {
			if p.Name == stoppedPod {
				lastPhase = string(p.Status.Phase)
			}
			if podReady(p) {
				ready++
			}
		}
		if len(pods) == 4 && ready == 4 {
			res.logf("all four instances Ready again; %s returned (phase %s)", stoppedPod, lastPhase)

			// Readiness here is the cluster health endpoint, which reports
			// write quorum -- so a Ready set is a set that has regained
			// quorum, not merely four running processes.
			if err := r.ensureBucket(ctx); err != nil {
				return res.fail("%v", err)
			}
			f, err := putVerified(ctx, r, r.key("g13-c5/post-heal"), 1<<20)
			if err != nil {
				return res.fail("write after recovery: %v", err)
			}
			if err := verifyObject(ctx, r, f); err != nil {
				return res.fail("read back after recovery: %v", err)
			}
			written = append(written, f)
			res.logf("wrote and verified %s on the recovered set", f.key)

			res.Limitations = "Heal is evidenced by the set regaining write quorum (the readiness probe is /minio/health/cluster) and by a verified write/read afterwards. It does not include `mc admin heal` output: that is Gate 24's healing-backlog monitoring, which owns the heal-time objective."
			return res.pass()
		}
		res.logf("waiting: %d/4 pods, %s phase %s", ready, stoppedPod, lastPhase)
	}
	return res.fail("%s did not return to Ready within 10 minutes (last phase %s): incomplete heal (stop condition)", stoppedPod, lastPhase)
}

// checkChecksumAndCount is G13-C6: "checksum and object count match".
//
// This is the durability claim, and it runs last on purpose: the corpus it
// verifies includes the objects written while one instance was down and the
// object written after it returned.
func checkChecksumAndCount(ctx context.Context, r *runner) result {
	res := result{Command: r.targetIdentity}

	if len(written) == 0 {
		res.Result = "BLOCKED"
		res.Limitations = "No objects were recorded by earlier checks in this invocation, so there is no corpus to verify. Run the full sequence."
		res.logf("BLOCKED: empty corpus")
		return res
	}

	var mismatched int
	for _, f := range written {
		if err := verifyObject(ctx, r, f); err != nil {
			res.logf("MISMATCH: %v", err)
			mismatched++
		}
	}
	if mismatched > 0 {
		return res.fail("%d of %d objects failed checksum verification after the failure and recovery", mismatched, len(written))
	}
	res.logf("all %d recorded objects read back byte-identical (sha256)", len(written))

	// Object count from the server's own listing, independent of the
	// harness's bookkeeping: a set that lost an object would still pass a
	// loop over a list it built itself.
	listed := 0
	// Scoped to this run's prefix, so objects left behind by an earlier run
	// neither inflate the count nor mask a missing object from this one.
	for obj := range r.s3.ListObjects(ctx, r.cfg.bucket, minio.ListObjectsOptions{
		Prefix:    r.runPrefix,
		Recursive: true,
	}) {
		if obj.Err != nil {
			return res.fail("list %s: %v", r.cfg.bucket, obj.Err)
		}
		listed++
	}
	if listed != len(written) {
		return res.fail("server lists %d objects under %s, the harness wrote %d", listed, r.runPrefix, len(written))
	}
	res.logf("server-side listing reports %d objects, matching the %d written", listed, len(written))

	return res.pass()
}
