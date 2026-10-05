// Package reconciler applies stream and consumer declarations to a NATS
// JetStream cluster. It creates what is missing, updates editable fields that
// drifted, and fails loudly without deleting when an un-editable field (such
// as storage type) differs. It never deletes a stream or consumer.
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
	if streamDrifted(got.Config, *want) {
		r.log.Info("updating stream", "stream", want.Name)
		_, err := r.js.UpdateStream(want, nats.Context(ctx))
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

// streamDrifted compares only the fields our declarations set. Read-only or
// server-derived fields (first/last sequence, state) are ignored.
func streamDrifted(got, want nats.StreamConfig) bool {
	return !stringSlicesEqual(got.Subjects, want.Subjects) ||
		got.Retention != want.Retention ||
		got.MaxAge != want.MaxAge ||
		got.MaxBytes != want.MaxBytes ||
		got.Duplicates != want.Duplicates ||
		got.Discard != want.Discard ||
		got.Replicas != want.Replicas
}

// consumerDrifted compares the declared consumer fields only.
func consumerDrifted(got, want nats.ConsumerConfig) bool {
	return got.DeliverPolicy != want.DeliverPolicy ||
		got.AckPolicy != want.AckPolicy ||
		got.AckWait != want.AckWait ||
		got.MaxDeliver != want.MaxDeliver ||
		got.ReplayPolicy != want.ReplayPolicy ||
		got.MaxAckPending != want.MaxAckPending ||
		got.FilterSubject != want.FilterSubject ||
		!durationSlicesEqual(got.BackOff, want.BackOff)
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
