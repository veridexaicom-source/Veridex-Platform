// Package reconciler applies stream and consumer declarations to a NATS
// JetStream cluster. It creates what is missing, updates editable fields that
// drifted, and fails loudly without deleting when an un-editable or destructive
// field (such as storage type or retention) differs. It never deletes.
package reconciler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/declarations"
)

type Reconciler struct {
	js  nats.JetStreamContext
	log *slog.Logger
}

func New(js nats.JetStreamContext, log *slog.Logger) *Reconciler {
	if log == nil {
		log = slog.Default()
	}
	return &Reconciler{js: js, log: log}
}

// Reconcile applies streams first, then consumers. A failure stops the run so
// the CronJob reports a non-zero exit and the next schedule retries the whole
// idempotent pass.
func (r *Reconciler) Reconcile(ctx context.Context, streams []nats.StreamConfig, consumers []declarations.ConsumerDecl) error {
	for i := range streams {
		if err := r.reconcileStream(ctx, &streams[i]); err != nil {
			return fmt.Errorf("stream %s: %w", streams[i].Name, err)
		}
	}
	for i := range consumers {
		if err := r.reconcileConsumer(ctx, &consumers[i]); err != nil {
			return fmt.Errorf("consumer %s/%s: %w", consumers[i].Stream, consumers[i].Durable, err)
		}
	}
	return nil
}

func (r *Reconciler) reconcileStream(ctx context.Context, want *nats.StreamConfig) error {
	got, err := r.js.StreamInfo(want.Name, nats.Context(ctx))
	if errors.Is(err, nats.ErrStreamNotFound) {
		r.log.Info("creating stream", "stream", want.Name)
		_, err := r.js.AddStream(want, nats.Context(ctx))
		return err
	}
	if err != nil {
		return err
	}

	// storage cannot be changed after creation; fail loudly rather than guess.
	if got.Config.Storage != want.Storage {
		return fmt.Errorf("storage drift (%s -> %s): cannot edit in place, refusing", got.Config.Storage, want.Storage)
	}
	// retention change is destructive (limits -> interest silently deletes
	// messages once consumers ack); refuse rather than apply it in place.
	if got.Config.Retention != want.Retention {
		return fmt.Errorf("retention drift (%s -> %s) is destructive, refusing", got.Config.Retention, want.Retention)
	}
	if streamDrifted(got.Config, *want) {
		r.log.Info("updating stream", "stream", want.Name)
		update := editableOverlay(got.Config, *want)
		_, err := r.js.UpdateStream(&update, nats.Context(ctx))
		return err
	}
	return nil
}

func (r *Reconciler) reconcileConsumer(ctx context.Context, want *declarations.ConsumerDecl) error {
	got, err := r.js.ConsumerInfo(want.Stream, want.Durable, nats.Context(ctx))
	if errors.Is(err, nats.ErrConsumerNotFound) {
		r.log.Info("creating consumer", "stream", want.Stream, "consumer", want.Durable)
		_, err := r.js.AddConsumer(want.Stream, &want.ConsumerConfig, nats.Context(ctx))
		return err
	}
	if err != nil {
		return err
	}
	if consumerDrifted(got.Config, want.ConsumerConfig) {
		r.log.Info("updating consumer", "stream", want.Stream, "consumer", want.Durable)
		_, err := r.js.UpdateConsumer(want.Stream, &want.ConsumerConfig, nats.Context(ctx))
		return err
	}
	return nil
}

// editableOverlay starts from the live config and overrides only the fields the
// declaration owns, so server-managed or out-of-band fields (max_msgs,
// deny_delete, allow_direct, ...) are preserved rather than reset to their zero
// values by UpdateStream.
func editableOverlay(got, want nats.StreamConfig) nats.StreamConfig {
	got.Subjects = want.Subjects
	got.MaxAge = want.MaxAge
	got.MaxBytes = want.MaxBytes
	got.Duplicates = want.Duplicates
	got.Discard = want.Discard
	got.Replicas = want.Replicas
	return got
}

// streamDrifted compares only the fields our declarations set and that are safe
// to edit. Storage and retention are guarded (fail-loudly) before this is
// reached; read-only/server-derived fields are ignored.
func streamDrifted(got, want nats.StreamConfig) bool {
	return !stringSlicesEqual(got.Subjects, want.Subjects) ||
		got.MaxAge != want.MaxAge ||
		got.MaxBytes != want.MaxBytes ||
		got.Duplicates != want.Duplicates ||
		got.Discard != want.Discard ||
		got.Replicas != want.Replicas
}

// consumerDrifted compares the declared consumer fields only.
func consumerDrifted(got, want nats.ConsumerConfig) bool {
	if got.DeliverPolicy != want.DeliverPolicy ||
		got.AckPolicy != want.AckPolicy ||
		got.AckWait != want.AckWait ||
		got.MaxDeliver != want.MaxDeliver ||
		got.ReplayPolicy != want.ReplayPolicy ||
		got.FilterSubject != want.FilterSubject ||
		got.Description != want.Description ||
		!durationSlicesEqual(got.BackOff, want.BackOff) {
		return true
	}
	// MaxAckPending is managed only when the declaration sets it; the server
	// defaults it to 1000 for explicit-ack consumers, so an unset value must not
	// read as permanent drift.
	if want.MaxAckPending != 0 && got.MaxAckPending != want.MaxAckPending {
		return true
	}
	return false
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func durationSlicesEqual(a, b []time.Duration) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
