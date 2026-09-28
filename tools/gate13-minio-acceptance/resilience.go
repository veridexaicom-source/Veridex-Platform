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
	// stoppedPod itself is set only once Delete actually succeeds, below --
	// setting it here, before the kill, meant every abort between this
	// point and the kill (a failed Delete call, or the pre-kill health
	// check added below) left stoppedPod pointing at a pod nothing had
	// touched. G13-C5 would then wait for "4/4 Ready" -- already true --
	// and record a PASS claiming a recovery that never happened, for a run
	// G13-C4 had already failed. Found by the genuine Tier 2 review of the
	// pre-kill health check, 2026-09-27.
	victim := pods[len(pods)-1]
	res.logf("target: pod %s on node %s", victim.Name, victim.Spec.NodeName)

	// A writer runs continuously across the kill. Its failures are counted,
	// not fatal: a handful of in-flight requests may legitimately fail at the
	// moment the drive disappears. What must not happen is that writes stop
	// succeeding afterwards.
	ioCtx, stopIO := context.WithCancel(ctx)
	defer stopIO()

	var (
		mu              sync.Mutex
		okBefore        int
		okAfter         int
		errsDuring      int
		cancelledAtStop int
		killed          time.Time
		fixtures        []objectFixture
		writerStopped   = make(chan struct{})
	)

	// Concurrent writers, not one.
	//
	// Tier 2 review of Gate 13, finding 8: this used to be a single sequential
	// goroutine, so the "hard-stop during I/O" evidence reflected one
	// serialized writer -- at most one request in flight when the instance
	// died. A real failure lands in the middle of many concurrent requests,
	// some mid-upload to the killed server. writerCount writers each keep a
	// request in flight continuously, so the kill interrupts several at once.
	//
	// Each writer owns a disjoint key range (w<n>-<seq>), so no two writers
	// ever race on one key and every fixture is attributable. All shared
	// counters stay under mu; the race-free property the review confirmed for
	// the single writer is kept, not traded for concurrency.
	const writerCount = 4
	var writers sync.WaitGroup
	for w := 0; w < writerCount; w++ {
		writers.Add(1)
		go func(w int) {
			defer writers.Done()
			for i := 0; ; i++ {
				select {
				case <-ioCtx.Done():
					return
				default:
				}
				key := r.key(fmt.Sprintf("g13-c4/during-io-w%d-%04d", w, i))
				f, err := putVerified(ioCtx, r, key, 256<<10)
				mu.Lock()
				switch {
				case err != nil:
					// Two kinds of error, both in-doubt. A request cut off
					// by the end of the write window is not a failure of the
					// set -- but it may still have committed server-side, so
					// G13-C6 must allow for it exactly as for a request the
					// kill interrupted. Counted apart only so the evidence
					// can report real errors honestly.
					if ioCtx.Err() != nil {
						cancelledAtStop++
					} else {
						errsDuring++
					}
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
		}(w)
	}
	go func() {
		writers.Wait()
		close(writerStopped)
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

	// Re-check health immediately before the kill, not just at the top of
	// this check. C1-C3 run for real time beforehand; if a second instance
	// dropped in that window (an OOM, a node blip), killing victim now would
	// take the set below write quorum (EC:2 on 4 drives needs 3) -- an
	// availability outage this check exists to rule out, not cause. Found by
	// the Tier 1 review of this harness (reviewer and author were the same
	// model, disclosed rather than claimed as Tier 2), 2026-09-27.
	//
	// Pod readiness alone is not enough: /minio/health/cluster returns 200
	// as long as the SET still has write quorum, so all 4 pods stay Ready
	// with one drive already offline or healing -- readiness cannot tell
	// "healthy" from "degraded but still serving", which is exactly the
	// case this check exists to catch. Found by the genuine (different-
	// model) Tier 2 review of the first version of this check, 2026-09-27.
	// driveHealthOK asks MinIO's own drive-count metrics directly.
	freshPods, err := r.minioPods(ctx)
	if err != nil {
		stopIO()
		<-writerStopped
		return res.fail("re-check pods before the kill: %v", err)
	}
	readyNow := 0
	for _, p := range freshPods {
		if podReady(p) {
			readyNow++
		}
	}
	driveOK, driveDetail, driveErr := driveHealthOK(ctx, r.restCfg)
	if driveErr != nil {
		stopIO()
		<-writerStopped
		return res.fail("re-check drive health before the kill: %v", driveErr)
	}
	if len(freshPods) != 4 || readyNow != 4 || !driveOK {
		stopIO()
		<-writerStopped
		return res.fail("refusing to hard-stop %s: %d/%d pods Ready (%s) immediately before the kill -- the set may already be degraded", victim.Name, readyNow, len(freshPods), driveDetail)
	}
	res.logf("pre-kill health confirmed: %d/4 pods Ready, %s", readyNow, driveDetail)

	grace := int64(0)
	if err := r.kube.CoreV1().Pods(r.cfg.namespace).Delete(ctx, victim.Name, metav1.DeleteOptions{
		GracePeriodSeconds: &grace,
	}); err != nil {
		stopIO()
		<-writerStopped
		return res.fail("delete pod %s: %v", victim.Name, err)
	}
	// Only now, after Delete has actually succeeded, is anything recorded as
	// stopped: an earlier assignment here meant every abort above this line
	// left stoppedPod pointing at a pod nothing had touched, and G13-C5
	// would then wait for "4/4 Ready" -- already true -- and record a PASS
	// claiming a recovery that never happened, for a run G13-C4 had already
	// failed. Found by the same Tier 2 review, 2026-09-27.
	stoppedPod = victim.Name
	mu.Lock()
	killed = time.Now()
	mu.Unlock()
	res.logf("hard-stopped %s at %s (grace period 0)", victim.Name, killed.UTC().Format(time.RFC3339))

	// Keep writing into the degraded set.
	time.Sleep(30 * time.Second)
	stopIO()
	<-writerStopped

	mu.Lock()
	gotAfter, gotErrs, gotCancelled := okAfter, errsDuring, cancelledAtStop
	written = append(written, fixtures...)
	// Each errored PUT is an in-doubt write, not a write that did not happen:
	// the object may be on the server even though this process never learned
	// so. G13-C6 reconciles against that range rather than an exact count.
	inDoubtWrites += errsDuring + cancelledAtStop
	mu.Unlock()

	if gotAfter == 0 {
		return res.fail("no write succeeded in the 30s after one instance was hard-stopped: the service did not remain available (stop condition: unavailable service after one failure)")
	}
	res.logf("%d concurrent writers: %d writes succeeded after the kill, %d errored, %d cut off at the end of the window (both counted in-doubt for G13-C6)", writerCount, gotAfter, gotErrs, gotCancelled)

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
	// The durability claim is "nothing the harness wrote is lost or altered",
	// which the byte-identical loop above already proved. The count is
	// reconciled as a RANGE, not an equality.
	//
	// Fewer objects than were recorded means the set lost an acknowledged
	// write -- a real failure, and the one this check exists to catch. More
	// than were recorded is only a failure if it exceeds the number of
	// in-doubt writes: a PUT that errored client-side during the hard kill may
	// still have committed, and MinIO is under no obligation to roll it back.
	//
	// An earlier version asserted exact equality and failed a run in which
	// MinIO had behaved correctly: 89 objects recorded, 1 errored PUT, 90 on
	// the server, and the on-disk keys formed a gapless during-io-0000..0088
	// sequence, so the "lost" write had in fact committed. Equality was the
	// wrong assertion for a check whose whole premise is an induced failure.
	switch {
	case listed < len(written):
		return res.fail("server lists %d objects under %s but %d were written and verified: the set lost an acknowledged write", listed, r.runPrefix, len(written))
	case listed > len(written)+inDoubtWrites:
		return res.fail("server lists %d objects under %s, more than the %d written plus %d in-doubt: unexplained objects", listed, r.runPrefix, len(written), inDoubtWrites)
	case listed == len(written):
		res.logf("server-side listing reports %d objects, matching the %d written", listed, len(written))
	default:
		res.logf("server-side listing reports %d objects against %d written and %d in-doubt: %d write(s) errored client-side during the kill but committed server-side, which is permitted", listed, len(written), inDoubtWrites, listed-len(written))
		res.Limitations = fmt.Sprintf("%d write(s) errored client-side during the failure injection and were found committed server-side. That is correct object-store behaviour for a request whose acknowledgement was lost, not data loss: every recorded object was re-read byte-identical.", listed-len(written))
	}

	return res.pass()
}
