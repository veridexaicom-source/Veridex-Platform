// Package declarations loads and validates the JetStream streams, consumers
// and users declared in Git under services/nats-jetstream/declarations.
//
// The declarations are the source of truth. The reconciler is the only writer
// of streams and consumers; no application service holds create/update/delete
// rights on either (scope §2.4 rule 3).
package declarations

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/nats-io/nats.go"
)

// ConsumerDecl is a JetStream consumer declaration plus the stream it binds to.
// The stream lives beside the consumer config because nats.ConsumerConfig
// itself carries no stream name.
type ConsumerDecl struct {
	Stream string `json:"stream"`
	nats.ConsumerConfig
}

// LoadStreams reads every *.json file under dir and unmarshals each into a
// nats.StreamConfig. Files are read in filename order so validation and
// reconciliation are reproducible across runs and machines.
func LoadStreams(dir string) ([]nats.StreamConfig, error) {
	files, err := jsonFiles(dir)
	if err != nil {
		return nil, err
	}
	streams := make([]nats.StreamConfig, 0, len(files))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("read stream %s: %w", f, err)
		}
		var cfg nats.StreamConfig
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return nil, fmt.Errorf("parse stream %s: %w", f, err)
		}
		streams = append(streams, cfg)
	}
	return streams, nil
}

// LoadConsumers reads every *.json file under dir into a ConsumerDecl, sorted
// by (stream, durable) for deterministic reconciliation.
func LoadConsumers(dir string) ([]ConsumerDecl, error) {
	files, err := jsonFiles(dir)
	if err != nil {
		return nil, err
	}
	consumers := make([]ConsumerDecl, 0, len(files))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("read consumer %s: %w", f, err)
		}
		var c ConsumerDecl
		if err := json.Unmarshal(raw, &c); err != nil {
			return nil, fmt.Errorf("parse consumer %s: %w", f, err)
		}
		consumers = append(consumers, c)
	}
	sort.Slice(consumers, func(i, j int) bool {
		if consumers[i].Stream != consumers[j].Stream {
			return consumers[i].Stream < consumers[j].Stream
		}
		return consumers[i].Durable < consumers[j].Durable
	})
	return consumers, nil
}

func jsonFiles(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("glob %s: %w", dir, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no *.json declarations in %s", dir)
	}
	sort.Strings(files)
	return files, nil
}
