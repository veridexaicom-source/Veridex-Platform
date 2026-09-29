package service

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Audit capture and chaining health (migration 037). The alerts that read
// these live in kubernetes/infrastructure/monitoring/vmalert-deployment.yaml,
// group auth-audit.
var (
	auditIntakeFallback = promauto.NewCounter(prometheus.CounterOpts{
		Name: "auth_audit_intake_fallback_total",
		Help: "Audit entries whose durable intake write failed and are held in process memory until the next flush; a crash before then loses them.",
	})
	auditBufferedEntries = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "auth_audit_buffered_entries",
		Help: "Audit entries held in process memory (intake write failed), awaiting the next flush.",
	})
	auditDropped = promauto.NewCounter(prometheus.CounterOpts{
		Name: "auth_audit_dropped_total",
		Help: "Audit entries dropped because the in-memory retry backlog was full. Any increase is lost audit data.",
	})
	auditPendingOldest = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "auth_audit_pending_oldest_seconds",
		Help: "Age of the oldest audit_intake row not yet chained into audit_logs; 0 when none waits.",
	})
	auditChainLastSuccess = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "auth_audit_chain_last_success_timestamp_seconds",
		Help: "Unix time of this process's last committed chain transaction.",
	})
	auditPartitionHorizon = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "auth_audit_partition_horizon_timestamp_seconds",
		Help: "Upper bound of the last ranged audit_logs partition; rows past it land in audit_logs_default.",
	})
	auditUnanchoredOldest = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "auth_audit_checkpoint_unanchored_oldest_seconds",
		Help: "Age of the oldest audit checkpoint whose WORM copy is not yet confirmed; 0 when none waits (migration 038).",
	})
	auditPartitionErrors = promauto.NewCounter(prometheus.CounterOpts{
		Name: "auth_audit_partition_maintenance_errors_total",
		Help: "Failed runs of audit_ensure_partitions.",
	})
)
