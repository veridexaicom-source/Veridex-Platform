package main

import (
	"fmt"
	"strings"
	"time"

	enumspb "go.temporal.io/api/enums/v1"
	historypb "go.temporal.io/api/history/v1"
)

// maxDuration is G14-C5's wall-clock limit: Completed within 15 min of start.
const maxDuration = 15 * time.Minute

const (
	verdictPass        = "PASS"
	verdictFail        = "FAIL"
	verdictNotEvidence = "NOT_EVIDENCE"
)

// summary is what the evidence records about one workflow history.
type summary struct {
	Started        time.Time      `json:"started"`
	TimerStarted   time.Time      `json:"timer_started,omitzero"`
	TimerFired     time.Time      `json:"timer_fired,omitzero"`
	Closed         time.Time      `json:"closed,omitzero"`
	Events         int            `json:"events"`
	Counts         map[string]int `json:"counts"`
	CompletedTypes []string       `json:"completed_activity_types"`
}

// evaluate applies G14-C5's PASS criteria to a closed workflow's history and
// the result the client received. It returns the summary and every criterion
// that failed; an empty slice means all criteria hold.
//
// "…TimedOut or …Terminated" is read strictly: an event of ANY type whose
// name ends in TIMED_OUT or TERMINATED fails the check, including
// WorkflowTaskTimedOut and ActivityTaskTimedOut, not only the
// WorkflowExecution* ones. The strict reading cannot turn a failure into a
// PASS; narrowing it needs a spec change, not a harness change.
func evaluate(events []*historypb.HistoryEvent, result, nonce string) (summary, []string) {
	s := summary{Events: len(events), Counts: map[string]int{}}
	var failures []string

	scheduled := map[int64]string{} // ActivityTaskScheduled event id -> activity type
	completedByType := map[string]int{}
	var forbidden []string

	for _, e := range events {
		t := e.GetEventType()
		name := strings.TrimPrefix(enumspb.EventType_name[int32(t)], "EVENT_TYPE_")
		s.Counts[name]++
		at := e.GetEventTime().AsTime()

		switch t {
		case enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_STARTED:
			s.Started = at
		case enumspb.EVENT_TYPE_TIMER_STARTED:
			s.TimerStarted = at
		case enumspb.EVENT_TYPE_TIMER_FIRED:
			s.TimerFired = at
		case enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_COMPLETED:
			s.Closed = at
		case enumspb.EVENT_TYPE_ACTIVITY_TASK_SCHEDULED:
			scheduled[e.GetEventId()] = e.GetActivityTaskScheduledEventAttributes().GetActivityType().GetName()
		case enumspb.EVENT_TYPE_ACTIVITY_TASK_COMPLETED:
			id := e.GetActivityTaskCompletedEventAttributes().GetScheduledEventId()
			typ, ok := scheduled[id]
			if !ok {
				failures = append(failures, fmt.Sprintf("ActivityTaskCompleted event %d refers to unscheduled event %d", e.GetEventId(), id))
				continue
			}
			completedByType[typ]++
			s.CompletedTypes = append(s.CompletedTypes, typ)
		}
		if t == enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_FAILED ||
			strings.HasSuffix(name, "_TIMED_OUT") || strings.HasSuffix(name, "_TERMINATED") {
			forbidden = append(forbidden, fmt.Sprintf("%s (event %d)", name, e.GetEventId()))
		}
	}

	if n := s.Counts["WORKFLOW_EXECUTION_COMPLETED"]; n != 1 {
		failures = append(failures, fmt.Sprintf("WorkflowExecutionCompleted count %d, want exactly 1", n))
	}
	if n := s.Counts["TIMER_FIRED"]; n != 1 {
		failures = append(failures, fmt.Sprintf("TimerFired count %d, want exactly 1", n))
	}
	if n := s.Counts["ACTIVITY_TASK_COMPLETED"]; n != 3 {
		failures = append(failures, fmt.Sprintf("ActivityTaskCompleted count %d, want exactly 3", n))
	}
	for _, typ := range activityTypes {
		if completedByType[typ] != 1 {
			failures = append(failures, fmt.Sprintf("activity %s completed %d times, want exactly 1", typ, completedByType[typ]))
		}
	}
	if len(forbidden) > 0 {
		failures = append(failures, "forbidden events: "+strings.Join(forbidden, ", "))
	}
	if want := expectedResult(nonce); result != want {
		failures = append(failures, fmt.Sprintf("result %q, want %q", result, want))
	}
	switch {
	case s.Started.IsZero():
		failures = append(failures, "no WorkflowExecutionStarted event")
	case s.Closed.IsZero():
		// already reported through the Completed count
	case s.Closed.Sub(s.Started) > maxDuration:
		failures = append(failures, fmt.Sprintf("completed after %s, limit %s", s.Closed.Sub(s.Started), maxDuration))
	}
	return s, failures
}

// verdictFor turns criterion failures into the evidence verdict. A run whose
// connection to the frontend did not verify the server certificate is never
// PASS: the spec's common rules say it is not evidence.
func verdictFor(failures []string, tlsVerified bool) string {
	switch {
	case len(failures) > 0:
		return verdictFail
	case !tlsVerified:
		return verdictNotEvidence
	default:
		return verdictPass
	}
}
