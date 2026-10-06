package outbox

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func testRegistry(t *testing.T) *Registry {
	t.Helper()
	r, err := NewRegistry(
		Schema{AggregateType: "document", EventType: "document.quarantined", Fields: map[string]Field{
			"document_id": {Kind: KindUUID},
			"level":       {Kind: KindEnum, Values: []string{"public", "internal", "restricted"}},
			"pages":       {Kind: KindInt, Optional: true},
			"rescan":      {Kind: KindBool, Optional: true},
			"at":          {Kind: KindTimestamp, Optional: true},
		}},
		Schema{AggregateType: "gate1_review_decision", EventType: "hitl.gate1.approved.v1", Fields: map[string]Field{
			"review_id": {Kind: KindUUID},
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func validEvent() Event {
	return Event{
		TenantID: uuid.New(), AggregateType: "document", AggregateID: uuid.New(), EventType: "document.quarantined",
		Data: map[string]any{"document_id": uuid.New(), "level": "internal"},
	}
}

func TestBuildValid(t *testing.T) {
	r := testRegistry(t)
	ev := validEvent()
	ev.Data["pages"] = 3
	ev.Data["rescan"] = true
	ev.Data["at"] = time.Date(2026, 10, 6, 12, 0, 0, 0, time.FixedZone("x", 3600))
	rw, err := r.build(ev, uuid.NewV7)
	if err != nil {
		t.Fatal(err)
	}
	if rw.subject != "veridex.document.document.quarantined" {
		t.Fatalf("subject %q", rw.subject)
	}
	if rw.id.Version() != 7 {
		t.Fatalf("id version %d", rw.id.Version())
	}
	if !strings.Contains(string(rw.data), `"at":"2026-10-06T11:00:00Z"`) {
		t.Fatalf("timestamp not normalized to UTC: %s", rw.data)
	}
}

// EG8, code side: every invalid event is rejected with ErrInvalidEvent.
func TestBuildRejects(t *testing.T) {
	r := testRegistry(t)
	cases := map[string]func(*Event){
		"unregistered type":   func(e *Event) { e.EventType = "document.deleted" },
		"wrong aggregate":     func(e *Event) { e.AggregateType = "file" },
		"nil tenant":          func(e *Event) { e.TenantID = uuid.Nil },
		"nil aggregate id":    func(e *Event) { e.AggregateID = uuid.Nil },
		"unknown field":       func(e *Event) { e.Data["note"] = "free text" },
		"free-text in uuid":   func(e *Event) { e.Data["document_id"] = "patient John Smith" },
		"enum not allowed":    func(e *Event) { e.Data["level"] = "top secret" },
		"enum wrong type":     func(e *Event) { e.Data["level"] = 3 },
		"int wrong type":      func(e *Event) { e.Data["pages"] = "3" },
		"float as int":        func(e *Event) { e.Data["pages"] = 3.5 },
		"bool wrong type":     func(e *Event) { e.Data["rescan"] = "true" },
		"timestamp as string": func(e *Event) { e.Data["at"] = "2026-10-06T12:00:00Z" },
		"required missing":    func(e *Event) { delete(e.Data, "level") },
		"nested object":       func(e *Event) { e.Data["document_id"] = map[string]any{"x": 1} },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			ev := validEvent()
			mutate(&ev)
			if _, err := r.build(ev, uuid.NewV7); !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("want ErrInvalidEvent, got %v", err)
			}
		})
	}
}

func TestBuildOversize(t *testing.T) {
	fields := map[string]Field{}
	data := map[string]any{}
	for i := 0; i < 400; i++ { // 400 UUIDs ≈ 18 KiB of compact JSON
		name := "f" + strings.Repeat("x", 10) + string(rune('a'+i%26)) + strings.Repeat("y", i/26)
		fields[name] = Field{Kind: KindUUID}
		data[name] = uuid.New()
	}
	r, err := NewRegistry(Schema{AggregateType: "document", EventType: "big", Fields: fields})
	if err != nil {
		t.Fatal(err)
	}
	ev := Event{TenantID: uuid.New(), AggregateType: "document", AggregateID: uuid.New(), EventType: "big", Data: data}
	if _, err := r.build(ev, uuid.NewV7); !errors.Is(err, ErrInvalidEvent) || !strings.Contains(err.Error(), "over") {
		t.Fatalf("want oversize rejection, got %v", err)
	}
}

func TestNewRegistryRejects(t *testing.T) {
	bad := []Schema{
		{AggregateType: "Document", EventType: "x"},                                                    // upper-case aggregate
		{AggregateType: "document", EventType: "x.>"},                                                  // wildcard
		{AggregateType: "document", EventType: "a.b.c.d.e"},                                            // too many tokens
		{AggregateType: "document", EventType: "x", Fields: map[string]Field{"Bad": {Kind: KindUUID}}}, // field name
		{AggregateType: "document", EventType: "x", Fields: map[string]Field{"e": {Kind: KindEnum}}},   // enum without values
		{AggregateType: "document", EventType: "x", Fields: map[string]Field{"u": {Kind: KindUUID, Values: []string{"a"}}}},
		{AggregateType: "document", EventType: "x", Fields: map[string]Field{"k": {Kind: 99}}},
	}
	for i, s := range bad {
		if _, err := NewRegistry(s); err == nil {
			t.Errorf("case %d: schema %+v accepted", i, s)
		}
	}
	if _, err := NewRegistry(Schema{AggregateType: "document", EventType: "x"}, Schema{AggregateType: "document", EventType: "x"}); err == nil {
		t.Error("duplicate registration accepted")
	}
}

// The Go formats must match the migration's CHECK constraints exactly, and
// real migrated names (scope §2.4) must pass.
func TestFormatsMatchMigration(t *testing.T) {
	up, _, err := RenderMigration(Roles{App: "a", Relay: "r", Operator: "o"})
	if err != nil {
		t.Fatal(err)
	}
	for _, re := range []string{aggregateTypeRe.String(), eventTypeRe.String()} {
		if !strings.Contains(up, "'"+re+"'") {
			t.Errorf("migration does not use the same pattern %s", re)
		}
	}
	for _, a := range []string{"document", "gate1_review_decision", "processing-authorization-decision", "upload_batch", "email_provider_event"} {
		if !aggregateTypeRe.MatchString(a) {
			t.Errorf("aggregate %q rejected", a)
		}
	}
	for _, e := range []string{"document.quarantined", "DocumentDeletionRequested", "HITLEscalation.created", "hitl.gate1.approved.v1", "document.uploaded"} {
		if !eventTypeRe.MatchString(e) {
			t.Errorf("event type %q rejected", e)
		}
	}
}

func TestRenderMigrationRejectsUnsafeRoles(t *testing.T) {
	for _, r := range []Roles{
		{App: "a; DROP TABLE x", Relay: "r", Operator: "o"},
		{App: "A", Relay: "r", Operator: "o"},
		{App: "a", Relay: "a", Operator: "o"},
		{App: "", Relay: "r", Operator: "o"},
	} {
		if _, _, err := RenderMigration(r); err == nil {
			t.Errorf("roles %+v accepted", r)
		}
	}
	up1, down1, err := RenderMigration(Roles{App: "svc_app", Relay: "svc_outbox_relay", Operator: "svc_outbox_operator"})
	if err != nil {
		t.Fatal(err)
	}
	up2, down2, _ := RenderMigration(Roles{App: "svc_app", Relay: "svc_outbox_relay", Operator: "svc_outbox_operator"})
	if up1 != up2 || down1 != down2 {
		t.Fatal("rendering is not deterministic")
	}
	if strings.Contains(up1, "{{") {
		t.Fatal("unrendered template left in output")
	}
}

func TestSubjects(t *testing.T) {
	got := testRegistry(t).Subjects()
	want := []string{"veridex.document.document.quarantined", "veridex.gate1_review_decision.hitl.gate1.approved.v1"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v", got)
	}
}
