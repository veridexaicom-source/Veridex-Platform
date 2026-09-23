package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	commonpb "go.temporal.io/api/common/v1"
	enumspb "go.temporal.io/api/enums/v1"
	historypb "go.temporal.io/api/history/v1"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/testsuite"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const testNonce = "20260923T150405Z-0a1b2c3d"

// --- workflow ---

func TestWorkflowReturnsExpectedResultAfterTimer(t *testing.T) {
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	env.RegisterActivity(Step1)
	env.RegisterActivity(Step2)
	env.RegisterActivity(Step3)

	var timers []time.Duration
	env.SetOnTimerScheduledListener(func(_ string, d time.Duration) { timers = append(timers, d) })
	var order []string
	env.SetOnActivityStartedListener(func(info *activity.Info, _ context.Context, _ converter.EncodedValues) {
		order = append(order, info.ActivityType.Name)
	})

	env.ExecuteWorkflow(C5Workflow, testNonce)
	if !env.IsWorkflowCompleted() {
		t.Fatal("workflow did not complete")
	}
	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	var got string
	if err := env.GetWorkflowResult(&got); err != nil {
		t.Fatal(err)
	}
	if got != expectedResult(testNonce) {
		t.Errorf("result %q, want %q", got, expectedResult(testNonce))
	}
	if len(timers) != 1 || timers[0] != 120*time.Second {
		t.Errorf("timers %v, want exactly one of 120s", timers)
	}
	if strings.Join(order, ",") != "Step1,Step2,Step3" {
		t.Errorf("activity order %v, want Step1,Step2,Step3", order)
	}
}

func TestWorkflowRetriesThroughActivityFailure(t *testing.T) {
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	env.RegisterActivity(Step1)
	env.RegisterActivity(Step2)
	env.RegisterActivity(Step3)
	calls := 0
	env.OnActivity(Step2, mock.Anything, testNonce).Return(func(ctx context.Context, n string) (string, error) {
		calls++
		if calls == 1 {
			return "", errors.New("simulated server restart")
		}
		return Step2(ctx, n)
	})

	env.ExecuteWorkflow(C5Workflow, testNonce)
	var got string
	if err := env.GetWorkflowResult(&got); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	if got != expectedResult(testNonce) || calls != 2 {
		t.Errorf("result %q after %d Step2 calls; want expected result after 2", got, calls)
	}
}

// --- verdict ---

// history builds a well-formed C5 history; mutate the result to make a bad one.
func history(t0 time.Time, closeAfter time.Duration) []*historypb.HistoryEvent {
	var h []*historypb.HistoryEvent
	add := func(typ enumspb.EventType, at time.Duration, attrs func(e *historypb.HistoryEvent)) {
		e := &historypb.HistoryEvent{EventId: int64(len(h) + 1), EventType: typ, EventTime: timestamppb.New(t0.Add(at))}
		if attrs != nil {
			attrs(e)
		}
		h = append(h, e)
	}
	activity := func(name string, at time.Duration) {
		add(enumspb.EVENT_TYPE_ACTIVITY_TASK_SCHEDULED, at, func(e *historypb.HistoryEvent) {
			e.Attributes = &historypb.HistoryEvent_ActivityTaskScheduledEventAttributes{ActivityTaskScheduledEventAttributes: &historypb.ActivityTaskScheduledEventAttributes{ActivityType: &commonpb.ActivityType{Name: name}}}
		})
		sched := int64(len(h))
		add(enumspb.EVENT_TYPE_ACTIVITY_TASK_STARTED, at, nil)
		add(enumspb.EVENT_TYPE_ACTIVITY_TASK_COMPLETED, at, func(e *historypb.HistoryEvent) {
			e.Attributes = &historypb.HistoryEvent_ActivityTaskCompletedEventAttributes{ActivityTaskCompletedEventAttributes: &historypb.ActivityTaskCompletedEventAttributes{ScheduledEventId: sched}}
		})
	}
	add(enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_STARTED, 0, nil)
	activity("Step1", time.Second)
	add(enumspb.EVENT_TYPE_TIMER_STARTED, 2*time.Second, nil)
	add(enumspb.EVENT_TYPE_TIMER_FIRED, 122*time.Second, nil)
	activity("Step2", 123*time.Second)
	activity("Step3", 124*time.Second)
	add(enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_COMPLETED, closeAfter, nil)
	return h
}

func TestVerdictPassesGoodHistoryOnlyWithVerifiedTLS(t *testing.T) {
	_, failures := evaluate(history(time.Now(), 125*time.Second), expectedResult(testNonce), testNonce)
	if len(failures) != 0 {
		t.Fatalf("good history failed: %v", failures)
	}
	if v := verdictFor(failures, true); v != verdictPass {
		t.Errorf("verified TLS: verdict %s, want PASS", v)
	}
	// Spec common rule: verification disabled is not evidence, never PASS.
	if v := verdictFor(failures, false); v != verdictNotEvidence {
		t.Errorf("plaintext: verdict %s, want NOT_EVIDENCE", v)
	}
}

// Every case here must fail: each is a way a broken run could try to pass.
func TestVerdictRejectsBadHistories(t *testing.T) {
	t0 := time.Now()
	insert := func(h []*historypb.HistoryEvent, typ enumspb.EventType) []*historypb.HistoryEvent {
		e := &historypb.HistoryEvent{EventId: 99, EventType: typ, EventTime: timestamppb.New(t0.Add(60 * time.Second))}
		return append(h[:len(h)-1:len(h)-1], e, h[len(h)-1])
	}
	drop := func(h []*historypb.HistoryEvent, typ enumspb.EventType) []*historypb.HistoryEvent {
		var out []*historypb.HistoryEvent
		for _, e := range h {
			if e.GetEventType() != typ {
				out = append(out, e)
			}
		}
		return out
	}
	renameActivity := func(h []*historypb.HistoryEvent, from, to string) []*historypb.HistoryEvent {
		for _, e := range h {
			if a := e.GetActivityTaskScheduledEventAttributes(); a != nil && a.GetActivityType().GetName() == from {
				a.ActivityType.Name = to
			}
		}
		return h
	}
	cases := map[string]struct {
		events []*historypb.HistoryEvent
		result string
	}{
		"wrong result":                 {history(t0, 125*time.Second), "step1:x|step2:x|step3:x"},
		"empty result":                 {history(t0, 125*time.Second), ""},
		"over 15 minutes":              {history(t0, 15*time.Minute+time.Second), expectedResult(testNonce)},
		"no timer fired":               {drop(history(t0, 125*time.Second), enumspb.EVENT_TYPE_TIMER_FIRED), expectedResult(testNonce)},
		"two timers fired":             {insert(history(t0, 125*time.Second), enumspb.EVENT_TYPE_TIMER_FIRED), expectedResult(testNonce)},
		"not completed":                {drop(history(t0, 125*time.Second), enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_COMPLETED), expectedResult(testNonce)},
		"same activity twice":          {renameActivity(history(t0, 125*time.Second), "Step3", "Step1"), expectedResult(testNonce)},
		"workflow task timed out":      {insert(history(t0, 125*time.Second), enumspb.EVENT_TYPE_WORKFLOW_TASK_TIMED_OUT), expectedResult(testNonce)},
		"activity task timed out":      {insert(history(t0, 125*time.Second), enumspb.EVENT_TYPE_ACTIVITY_TASK_TIMED_OUT), expectedResult(testNonce)},
		"workflow execution failed":    {insert(history(t0, 125*time.Second), enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_FAILED), expectedResult(testNonce)},
		"workflow terminated":          {insert(history(t0, 125*time.Second), enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_TERMINATED), expectedResult(testNonce)},
		"workflow execution timed out": {insert(history(t0, 125*time.Second), enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_TIMED_OUT), expectedResult(testNonce)},
		"empty history":                {nil, expectedResult(testNonce)},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, failures := evaluate(c.events, c.result, testNonce)
			if v := verdictFor(failures, true); v != verdictFail {
				t.Errorf("verdict %s, want FAIL", v)
			}
		})
	}
}

func TestVerdictRejectsCompletionOfUnscheduledActivity(t *testing.T) {
	h := history(time.Now(), 125*time.Second)
	for _, e := range h {
		if a := e.GetActivityTaskCompletedEventAttributes(); a != nil {
			a.ScheduledEventId = 1000
			break
		}
	}
	if _, failures := evaluate(h, expectedResult(testNonce), testNonce); len(failures) == 0 {
		t.Error("completion of an unscheduled activity passed")
	}
}

// --- configuration ---

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestConfigRefusesPlaintextUnlessExplicit(t *testing.T) {
	if _, err := parseConfig(nil, env(nil)); err == nil {
		t.Error("no CA and no -allow-plaintext was accepted")
	}
	if _, err := parseConfig([]string{"-allow-plaintext"}, env(map[string]string{"TEMPORAL_TLS_CA_FILE": "/ca.crt"})); err == nil {
		t.Error("-allow-plaintext together with a CA file was accepted")
	}
	cfg, err := parseConfig([]string{"-allow-plaintext"}, env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if !nonceRE.MatchString(cfg.nonce) {
		t.Errorf("generated nonce %q does not match the spec format", cfg.nonce)
	}
}

func TestConfigRejectsMalformedNonce(t *testing.T) {
	for _, n := range []string{"abc", "20260923T150405Z-0A1B2C3D", "20260923T150405Z-0a1b2c3", "20260923-0a1b2c3d", "20260923T150405Z-0a1b2c3d\n"} {
		if _, err := parseConfig([]string{"-allow-plaintext", "-nonce", n}, env(nil)); err == nil {
			t.Errorf("nonce %q accepted", n)
		}
	}
	if _, err := parseConfig([]string{"-allow-plaintext", "-nonce", testNonce}, env(nil)); err != nil {
		t.Errorf("valid nonce rejected: %v", err)
	}
}

func TestTLSConfigVerifiesAgainstGivenCAOnly(t *testing.T) {
	dir := t.TempDir()
	junk := filepath.Join(dir, "junk.crt")
	if err := os.WriteFile(junk, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := tlsConfig(config{caFile: junk}); err == nil {
		t.Error("a CA file with no certificate was accepted")
	}
	if _, err := tlsConfig(config{caFile: filepath.Join(dir, "missing.crt")}); err == nil {
		t.Error("a missing CA file was accepted")
	}
	if tc, err := tlsConfig(config{}); tc != nil || err != nil {
		t.Errorf("no CA file: got %v, %v; want nil, nil", tc, err)
	}

	ca := filepath.Join(dir, "ca.crt")
	if err := os.WriteFile(ca, selfSignedPEM(t), 0o600); err != nil {
		t.Fatal(err)
	}
	tc, err := tlsConfig(config{caFile: ca, serverName: "temporal-frontend.veridex-messaging.svc"})
	if err != nil {
		t.Fatal(err)
	}
	if tc.InsecureSkipVerify || tc.RootCAs == nil || tc.MinVersion != tls.VersionTLS13 || tc.ServerName != "temporal-frontend.veridex-messaging.svc" {
		t.Errorf("tls config does not verify strictly against the CA: %+v", tc)
	}
}

func selfSignedPEM(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}
