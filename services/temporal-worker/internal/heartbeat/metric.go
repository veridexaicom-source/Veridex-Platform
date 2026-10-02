package heartbeat

import (
	"context"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

// ActivityPublishHeartbeatMetric is the v2 activity (worker plan D13).
const ActivityPublishHeartbeatMetric = "PublishHeartbeatMetric"

// MetricLastTick is the gauge the liveness alert reads (worker plan D14):
// the workflow time of the newest tick this worker process has published.
// Each replica exports its own; the alert takes the max across replicas.
const MetricLastTick = "veridex_temporal_worker_heartbeat_last_tick_timestamp_seconds"

// Publisher exports the newest tick time. Publishing is monotonic, so a
// repeated or late tick never moves the gauge backwards.
type Publisher struct {
	mu    sync.Mutex
	last  float64
	gauge prometheus.Gauge
}

// NewPublisher registers the gauge with reg.
func NewPublisher(reg prometheus.Registerer) (*Publisher, error) {
	g := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: MetricLastTick,
		Help: "Workflow time (Unix seconds) of the newest HeartbeatWorkflow tick published by this worker.",
	})
	if err := reg.Register(g); err != nil {
		return nil, err
	}
	return &Publisher{gauge: g}, nil
}

// PublishHeartbeatMetric sets the gauge to tick.At unless a later tick was
// already published.
func (p *Publisher) PublishHeartbeatMetric(_ context.Context, tick Tick) error {
	at := float64(tick.At.UnixNano()) / 1e9
	p.mu.Lock()
	defer p.mu.Unlock()
	if at > p.last {
		p.last = at
		p.gauge.Set(at)
	}
	return nil
}
