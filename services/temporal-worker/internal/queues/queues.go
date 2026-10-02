// Package queues is the task-queue registry for this worker
// (docs/architecture/temporal-task-queue-registry.md). Names follow
// <owning-service>-<purpose> (scope §2.2). A queue is added here only when a
// workflow that runs on it is built.
package queues

// Liveness carries HeartbeatWorkflow, the worker's own liveness proof (T0).
const Liveness = "temporal-worker-liveness"
