// Package mover implements the dead-letter mover. JetStream does not
// dead-letter automatically: when a message hits max_deliver, or a handler
// Terminates it, NATS emits an advisory that is only delivered to subscribers
// connected at that moment. The ADVISORIES stream stores those advisories so
// a mover that was down can catch up. The mover consumes ADVISORIES, reads the
// original message by stream sequence, and copies it to the DEADLETTER stream.
package mover

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/nats-io/nats.go"
)

const (
	advisoryStream   = "ADVISORIES"
	durableName      = "deadletter-mover"
	deadletterPrefix = "veridex.deadletter."
	fetchBatch       = 32
	redeliverBackoff = 30 * time.Second

	// JetStream advisory type strings (DOCUMENTED, NATS advisory schema;
	// VERIFIED against a real NATS 2.14 server by the integration test).
	advisoryTypeMaxDeliveries = "io.nats.jetstream.advisory.v1.max_deliveries"
	advisoryTypeTerminated    = "io.nats.jetstream.advisory.v1.terminated"
)

// Mover consumes the ADVISORIES stream and copies dead-lettered messages to
// DEADLETTER. It is idempotent: the DEADLETTER publish carries a Nats-Msg-Id
// derived from (source stream, sequence), so the stream's duplicate window
// drops a re-publish of the same message.
type Mover struct {
	js  nats.JetStreamContext
	log *slog.Logger
}

func New(js nats.JetStreamContext, log *slog.Logger) *Mover {
	if log == nil {
		log = slog.Default()
	}
	return &Mover{js: js, log: log}
}

// Run blocks until ctx is cancelled. It binds the durable consumer the
// reconciler declared on ADVISORIES; if that consumer does not exist the mover
// fails loudly rather than creating one at runtime.
func (m *Mover) Run(ctx context.Context) error {
	sub, err := m.js.PullSubscribe("", durableName, nats.BindStream(advisoryStream))
	if err != nil {
		return fmt.Errorf("bind %s consumer %s: %w", advisoryStream, durableName, err)
	}
	defer sub.Unsubscribe()

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		msgs, err := sub.Fetch(fetchBatch, nats.MaxWait(2*time.Second))
		if err != nil {
			if errors.Is(err, nats.ErrTimeout) {
				continue
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			m.log.Error("fetch advisories", "error", err)
			time.Sleep(time.Second)
			continue
		}
		for _, msg := range msgs {
			if err := m.handle(ctx, msg); err != nil {
				m.log.Error("handle advisory", "error", err, "subject", msg.Subject)
				_ = msg.NakWithDelay(redeliverBackoff)
				continue
			}
			_ = msg.Ack()
		}
	}
}

// advisory is the subset of the JetStream advisory payload the mover needs.
type advisory struct {
	Type      string `json:"type"`
	Stream    string `json:"stream"`
	Consumer  string `json:"consumer"`
	StreamSeq uint64 `json:"stream_seq"`
	Reason    string `json:"reason"`
}

func (m *Mover) handle(ctx context.Context, msg *nats.Msg) error {
	var adv advisory
	if err := json.Unmarshal(msg.Data, &adv); err != nil {
		// Malformed advisory can never become valid: terminate, do not retry.
		_ = msg.Term()
		return fmt.Errorf("malformed advisory %s: %w", msg.Subject, err)
	}
	if adv.Type != advisoryTypeMaxDeliveries && adv.Type != advisoryTypeTerminated {
		return nil // not a dead-lettering advisory; ack and ignore
	}
	if adv.Stream == "" || adv.StreamSeq == 0 {
		_ = msg.Term()
		return fmt.Errorf("advisory missing stream or stream_seq")
	}

	orig, err := m.js.GetMsg(adv.Stream, adv.StreamSeq, nats.Context(ctx))
	if err != nil {
		if errors.Is(err, nats.ErrMsgNotFound) {
			// Original aged out or was evicted before the copy. Nothing to copy:
			// ack so the advisory does not retry forever.
			m.log.Error("original gone before copy", "stream", adv.Stream, "seq", adv.StreamSeq)
			return nil
		}
		return fmt.Errorf("get original %s/%d: %w", adv.Stream, adv.StreamSeq, err)
	}

	seq := strconv.FormatUint(adv.StreamSeq, 10)
	hdr := nats.Header{
		"X-Original-Stream":  {adv.Stream},
		"X-Original-Subject": {orig.Subject},
		"X-Original-Seq":     {seq},
		"X-Consumer":         {adv.Consumer},
		"X-Advisory-Reason":  {adv.Reason},
	}
	for k, vs := range orig.Header {
		if _, exists := hdr[k]; !exists {
			hdr[k] = vs
		}
	}

	_, err = m.js.PublishMsg(&nats.Msg{
		Subject: deadletterPrefix + adv.Stream + "." + seq,
		Header:  hdr,
		Data:    orig.Data,
	}, nats.MsgId(adv.Stream+"."+seq))
	if err != nil {
		return fmt.Errorf("publish deadletter %s/%s: %w", adv.Stream, seq, err)
	}
	return nil
}
