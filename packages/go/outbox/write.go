// Package outbox is the transactional outbox shared by every publishing
// service (units 53-54; contract in CONTRACT.md). This file is unit 53's
// write side: the schema registry and Write. The relay is a later deliverable.
package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Same formats as the migration's CHECK constraints.
var (
	aggregateTypeRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}$`)
	eventTypeRe     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,62}(\.[A-Za-z0-9_-]{1,63}){0,3}$`)
	fieldNameRe     = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)
)

const (
	// MaxDataBytes caps the compact JSON of Data. The database allows 16 KiB
	// of jsonb text, which is longer than compact JSON, so this trips first.
	MaxDataBytes = 12 * 1024
	maxSubject   = 255
)

// Kind is what a Data field may hold. There is no free-form string kind:
// event data carries IDs and enumerations only (invariant 7).
type Kind int

const (
	KindUUID Kind = iota + 1
	KindEnum
	KindInt
	KindBool
	KindTimestamp
)

// Field describes one allowed Data field.
type Field struct {
	Kind     Kind
	Values   []string // KindEnum only: the allowed values
	Optional bool     // default: required
}

// Schema registers one event type. Data is flat in envelope version 1.
type Schema struct {
	AggregateType string
	EventType     string
	Fields        map[string]Field
}

// Event is what a service writes.
type Event struct {
	TenantID      uuid.UUID
	AggregateType string
	AggregateID   uuid.UUID
	EventType     string
	Data          map[string]any
}

// ErrInvalidEvent wraps every validation failure from Write.
var ErrInvalidEvent = errors.New("outbox: invalid event")

// Registry is a service's set of event schemas. It is immutable after
// NewRegistry, so it is safe to share.
type Registry struct {
	schemas map[string]Schema
}

func key(aggregateType, eventType string) string { return aggregateType + "\x00" + eventType }

// NewRegistry validates and registers schemas.
func NewRegistry(schemas ...Schema) (*Registry, error) {
	r := &Registry{schemas: map[string]Schema{}}
	for _, s := range schemas {
		if !aggregateTypeRe.MatchString(s.AggregateType) {
			return nil, fmt.Errorf("outbox: aggregate type %q has an invalid format", s.AggregateType)
		}
		if !eventTypeRe.MatchString(s.EventType) {
			return nil, fmt.Errorf("outbox: event type %q has an invalid format", s.EventType)
		}
		if l := len(Subject(s.AggregateType, s.EventType)); l > maxSubject {
			return nil, fmt.Errorf("outbox: subject for %s/%s is %d bytes, over %d", s.AggregateType, s.EventType, l, maxSubject)
		}
		for name, f := range s.Fields {
			if !fieldNameRe.MatchString(name) {
				return nil, fmt.Errorf("outbox: %s/%s field %q has an invalid name", s.AggregateType, s.EventType, name)
			}
			switch f.Kind {
			case KindUUID, KindInt, KindBool, KindTimestamp:
				if len(f.Values) > 0 {
					return nil, fmt.Errorf("outbox: %s/%s field %q: values are for enums only", s.AggregateType, s.EventType, name)
				}
			case KindEnum:
				if len(f.Values) == 0 {
					return nil, fmt.Errorf("outbox: %s/%s enum field %q has no values", s.AggregateType, s.EventType, name)
				}
			default:
				return nil, fmt.Errorf("outbox: %s/%s field %q has an unknown kind", s.AggregateType, s.EventType, name)
			}
		}
		k := key(s.AggregateType, s.EventType)
		if _, dup := r.schemas[k]; dup {
			return nil, fmt.Errorf("outbox: %s/%s registered twice", s.AggregateType, s.EventType)
		}
		r.schemas[k] = s
	}
	return r, nil
}

// Subject is the scope §2.2 rule: veridex.<aggregate_type>.<event_type>.
func Subject(aggregateType, eventType string) string {
	return "veridex." + aggregateType + "." + eventType
}

// Subjects lists every subject the registry can write, sorted. D9 checks
// these against the declared streams and NATS users.
func (r *Registry) Subjects() []string {
	out := make([]string, 0, len(r.schemas))
	for _, s := range r.schemas {
		out = append(out, Subject(s.AggregateType, s.EventType))
	}
	sort.Strings(out)
	return out
}

// row is a validated outbox row.
type row struct {
	id            uuid.UUID
	tenantID      uuid.UUID
	aggregateType string
	aggregateID   uuid.UUID
	eventType     string
	subject       string
	data          []byte
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidEvent, fmt.Sprintf(format, args...))
}

// build validates ev against the registry and produces the row Write inserts.
func (r *Registry) build(ev Event, newID func() (uuid.UUID, error)) (row, error) {
	s, ok := r.schemas[key(ev.AggregateType, ev.EventType)]
	if !ok {
		return row{}, invalid("event type %s/%s is not registered", ev.AggregateType, ev.EventType)
	}
	if ev.TenantID == uuid.Nil {
		return row{}, invalid("tenant ID is required")
	}
	if ev.AggregateID == uuid.Nil {
		return row{}, invalid("aggregate ID is required")
	}
	clean := make(map[string]any, len(ev.Data))
	for name, v := range ev.Data {
		f, known := s.Fields[name]
		if !known {
			return row{}, invalid("%s/%s: field %q is not in the schema", ev.AggregateType, ev.EventType, name)
		}
		cv, err := normalize(f, v)
		if err != nil {
			return row{}, invalid("%s/%s: field %q: %v", ev.AggregateType, ev.EventType, name, err)
		}
		clean[name] = cv
	}
	for name, f := range s.Fields {
		if _, present := ev.Data[name]; !present && !f.Optional {
			return row{}, invalid("%s/%s: required field %q is missing", ev.AggregateType, ev.EventType, name)
		}
	}
	data, err := json.Marshal(clean) // compact; map keys sorted
	if err != nil {
		return row{}, invalid("encode data: %v", err)
	}
	if len(data) > MaxDataBytes {
		return row{}, invalid("data is %d bytes, over %d", len(data), MaxDataBytes)
	}
	id, err := newID()
	if err != nil {
		return row{}, fmt.Errorf("outbox: new UUIDv7: %w", err)
	}
	return row{
		id: id, tenantID: ev.TenantID, aggregateType: ev.AggregateType, aggregateID: ev.AggregateID,
		eventType: ev.EventType, subject: Subject(ev.AggregateType, ev.EventType), data: data,
	}, nil
}

// normalize checks one value against its field and returns the canonical
// JSON value. Strings are accepted only as UUIDs or enum values.
func normalize(f Field, v any) (any, error) {
	switch f.Kind {
	case KindUUID:
		switch x := v.(type) {
		case uuid.UUID:
			return x.String(), nil
		case string:
			u, err := uuid.Parse(x)
			if err != nil {
				return nil, errors.New("not a UUID")
			}
			return u.String(), nil
		}
		return nil, fmt.Errorf("want a UUID, got %T", v)
	case KindEnum:
		x, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("want an enum string, got %T", v)
		}
		for _, allowed := range f.Values {
			if x == allowed {
				return x, nil
			}
		}
		return nil, fmt.Errorf("%q is not an allowed value", x)
	case KindInt:
		switch x := v.(type) {
		case int:
			return int64(x), nil
		case int32:
			return int64(x), nil
		case int64:
			return x, nil
		}
		return nil, fmt.Errorf("want an integer, got %T", v)
	case KindBool:
		if x, ok := v.(bool); ok {
			return x, nil
		}
		return nil, fmt.Errorf("want a bool, got %T", v)
	case KindTimestamp:
		if x, ok := v.(time.Time); ok {
			return x.UTC().Format(time.RFC3339Nano), nil
		}
		return nil, fmt.Errorf("want a time.Time, got %T", v)
	}
	return nil, errors.New("unknown kind")
}

// insertSQL is a plain INSERT: RETURNING or ON CONFLICT would need SELECT,
// which the application role does not have.
const insertSQL = `INSERT INTO public.outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data)
VALUES ($1, $2, $3, $4, $5, $6, $7)`

// Write validates ev and inserts its outbox row in the caller's transaction,
// so the row commits or rolls back with the business change. The caller's
// transaction must already carry the tenant context
// (app.current_tenant_id); the database refuses a row for any other tenant.
// On a validation error the caller must roll back.
func (r *Registry) Write(ctx context.Context, tx pgx.Tx, ev Event) (uuid.UUID, error) {
	rw, err := r.build(ev, uuid.NewV7)
	if err != nil {
		return uuid.Nil, err
	}
	if _, err := tx.Exec(ctx, insertSQL, rw.id, rw.tenantID, rw.aggregateType, rw.aggregateID, rw.eventType, rw.subject, rw.data); err != nil {
		return uuid.Nil, fmt.Errorf("outbox: insert: %w", err)
	}
	return rw.id, nil
}
