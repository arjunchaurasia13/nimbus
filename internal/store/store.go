// Package store defines how Nimbus persists jobs and, crucially, how workers
// claim them. The rest of the platform depends on the Store interface rather
// than on Postgres directly (dependency inversion): this keeps the domain and
// service layers ignorant of SQL and lets us fake the store in tests.
package store

import (
	"context"
	"errors"

	"github.com/arjunchaurasia13/nimbus/internal/job"
)

// ErrNotFound is returned when a job does not exist (or an update matched no row).
var ErrNotFound = errors.New("job not found")

// ErrNoJobsQueued is returned by Claim when there is currently no work to hand out.
// It is an expected, non-exceptional condition: workers poll and get this often.
var ErrNoJobsQueued = errors.New("no queued jobs available")

// Store persists jobs and hands them out to workers.
type Store interface {
	// Create inserts a new job.
	Create(ctx context.Context, j *job.Job) error

	// Get fetches a job by id, or ErrNotFound.
	Get(ctx context.Context, id string) (*job.Job, error)

	// Claim atomically finds one QUEUED job, marks it RUNNING for the given
	// worker, and returns it. Concurrent callers never receive the same job.
	// Returns ErrNoJobsQueued when nothing is available.
	Claim(ctx context.Context, workerID string) (*job.Job, error)

	// Heartbeat refreshes a running job's liveness timestamp. It succeeds only
	// if the job exists, is RUNNING, and is owned by this worker.
	Heartbeat(ctx context.Context, id, workerID string) error

	// UpdateStatus persists the mutable status fields of a job (used to record
	// success, failure, or a requeue for retry).
	UpdateStatus(ctx context.Context, j *job.Job) error
}
