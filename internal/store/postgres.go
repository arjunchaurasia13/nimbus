package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/arjunchaurasia13/nimbus/internal/job"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// jobColumns is the canonical column list, shared by every query so SELECT and
// RETURNING stay in lockstep with scanJob's argument order.
const jobColumns = `id, spec, state, attempts, worker_id, last_heartbeat, message, created_at, updated_at`

// PostgresStore is the Postgres-backed implementation of Store.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// Compile-time proof that PostgresStore satisfies the Store interface. If a
// method signature drifts, the build breaks here instead of at some call site.
var _ Store = (*PostgresStore)(nil)

// NewPostgresStore opens a connection pool and verifies the database is reachable.
func NewPostgresStore(ctx context.Context, dsn string) (*PostgresStore, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return &PostgresStore{pool: pool}, nil
}

// Close releases all pooled connections.
func (s *PostgresStore) Close() { s.pool.Close() }

func (s *PostgresStore) Create(ctx context.Context, j *job.Job) error {
	specJSON, err := json.Marshal(j.Spec)
	if err != nil {
		return fmt.Errorf("marshal spec: %w", err)
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO jobs (`+jobColumns+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		j.ID, specJSON, j.Status.State, j.Status.Attempts,
		nullString(j.Status.WorkerID), nullTime(j.Status.LastHeartbeat),
		nullString(j.Status.Message), j.CreatedAt, j.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert job: %w", err)
	}
	return nil
}

func (s *PostgresStore) Get(ctx context.Context, id string) (*job.Job, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+jobColumns+` FROM jobs WHERE id = $1`, id)
	j, err := scanJob(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return j, err
}

// Claim is the heart of the pull model. It runs in a transaction so that
// "find a queued job" and "mark it mine" are a single atomic step.
//
// FOR UPDATE SKIP LOCKED is what makes concurrent claims safe: FOR UPDATE locks
// the selected row for the duration of the transaction; SKIP LOCKED tells other
// concurrent transactions to ignore already-locked rows and grab the next one
// instead. Two workers polling at the same instant therefore receive two
// different jobs, with no waiting and no double dispatch — and no message broker.
func (s *PostgresStore) Claim(ctx context.Context, workerID string) (*job.Job, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	// Rollback is a safety net: it is a no-op once we have committed, but if any
	// step below fails or panics, the transaction is cleanly abandoned.
	defer tx.Rollback(ctx)

	var id string
	err = tx.QueryRow(ctx, `
		SELECT id FROM jobs
		WHERE state = $1
		ORDER BY created_at
		FOR UPDATE SKIP LOCKED
		LIMIT 1`, job.StateQueued).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNoJobsQueued
	}
	if err != nil {
		return nil, fmt.Errorf("select for claim: %w", err)
	}

	// QUEUED -> RUNNING, stamped with this worker and a fresh heartbeat.
	row := tx.QueryRow(ctx, `
		UPDATE jobs
		SET state = $1, worker_id = $2, attempts = attempts + 1,
		    last_heartbeat = now(), updated_at = now()
		WHERE id = $3
		RETURNING `+jobColumns, job.StateRunning, workerID, id)
	claimed, err := scanJob(row)
	if err != nil {
		return nil, fmt.Errorf("update claim: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit claim: %w", err)
	}
	return claimed, nil
}

func (s *PostgresStore) Heartbeat(ctx context.Context, id, workerID string) error {
	// The worker_id and state predicates are a fence: only the worker that owns
	// a still-RUNNING job may refresh its heartbeat. A stale/evicted worker
	// cannot resurrect a job that was already requeued or reassigned.
	tag, err := s.pool.Exec(ctx, `
		UPDATE jobs
		SET last_heartbeat = now(), updated_at = now()
		WHERE id = $1 AND worker_id = $2 AND state = $3`,
		id, workerID, job.StateRunning)
	if err != nil {
		return fmt.Errorf("heartbeat: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) UpdateStatus(ctx context.Context, j *job.Job) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE jobs
		SET state = $1, attempts = $2, worker_id = $3,
		    last_heartbeat = $4, message = $5, updated_at = $6
		WHERE id = $7`,
		j.Status.State, j.Status.Attempts, nullString(j.Status.WorkerID),
		nullTime(j.Status.LastHeartbeat), nullString(j.Status.Message),
		j.UpdatedAt, j.ID)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// scanable is satisfied by both pgx.Row and the row returned by QueryRow, so
// one scanJob helper works for SELECT and UPDATE ... RETURNING alike.
type scanable interface {
	Scan(dest ...any) error
}

func scanJob(row scanable) (*job.Job, error) {
	var (
		j        job.Job
		specJSON []byte
		// Nullable columns scan into pointers so a SQL NULL becomes a nil,
		// which we then flatten to the zero value on the domain struct.
		workerID *string
		lastHB   *time.Time
		message  *string
	)
	if err := row.Scan(&j.ID, &specJSON, &j.Status.State, &j.Status.Attempts,
		&workerID, &lastHB, &message, &j.CreatedAt, &j.UpdatedAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(specJSON, &j.Spec); err != nil {
		return nil, fmt.Errorf("unmarshal spec: %w", err)
	}
	if workerID != nil {
		j.Status.WorkerID = *workerID
	}
	if lastHB != nil {
		j.Status.LastHeartbeat = *lastHB
	}
	if message != nil {
		j.Status.Message = *message
	}
	return &j, nil
}

// nullString maps Go's empty string to a SQL NULL, keeping "unset" distinct
// from "explicitly empty" in the database.
func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// nullTime maps the zero time to a SQL NULL.
func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}
