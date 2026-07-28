package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/arjunchaurasia13/nimbus/internal/job"
)

// newTestStore connects to the DSN in NIMBUS_TEST_DSN and truncates the jobs
// table so each test starts from a clean slate. If the env var is unset the
// test is skipped, so `go test ./...` still passes on a machine with no DB.
func newTestStore(t *testing.T) *PostgresStore {
	t.Helper()
	dsn := os.Getenv("NIMBUS_TEST_DSN")
	if dsn == "" {
		t.Skip("set NIMBUS_TEST_DSN to run store integration tests")
	}
	ctx := context.Background()
	s, err := NewPostgresStore(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := s.pool.Exec(ctx, `TRUNCATE jobs`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	t.Cleanup(s.Close)
	return s
}

// queuedJob builds a job already in the QUEUED state, ready to be claimed.
func queuedJob(t *testing.T, id string) *job.Job {
	t.Helper()
	j := job.New(id, job.Spec{Image: "busybox", Command: []string{"echo", id}})
	if err := j.TransitionTo(job.StateQueued); err != nil {
		t.Fatalf("to queued: %v", err)
	}
	return j
}

func TestCreateAndGet(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	want := queuedJob(t, "job-1")
	if err := s.Create(ctx, want); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := s.Get(ctx, "job-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Status.State != job.StateQueued {
		t.Errorf("state: want QUEUED, got %s", got.Status.State)
	}
	if got.Spec.Image != "busybox" || len(got.Spec.Command) != 2 {
		t.Errorf("spec not round-tripped: %+v", got.Spec)
	}
}

func TestGetNotFound(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Get(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestClaimMarksRunning(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	if err := s.Create(ctx, queuedJob(t, "job-1")); err != nil {
		t.Fatalf("create: %v", err)
	}

	claimed, err := s.Claim(ctx, "worker-A")
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if claimed.Status.State != job.StateRunning {
		t.Errorf("state: want RUNNING, got %s", claimed.Status.State)
	}
	if claimed.Status.WorkerID != "worker-A" {
		t.Errorf("worker: want worker-A, got %q", claimed.Status.WorkerID)
	}
	if claimed.Status.Attempts != 1 {
		t.Errorf("attempts: want 1, got %d", claimed.Status.Attempts)
	}
}

func TestClaimEmptyReturnsErrNoJobsQueued(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Claim(context.Background(), "worker-A"); !errors.Is(err, ErrNoJobsQueued) {
		t.Fatalf("want ErrNoJobsQueued, got %v", err)
	}
}

// TestConcurrentClaimNoDoubleDispatch is the guarantee that justifies our whole
// "Postgres is the queue" decision: with many workers claiming at once, every
// job is handed to exactly one worker.
func TestConcurrentClaimNoDoubleDispatch(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	const numJobs = 50
	for i := 0; i < numJobs; i++ {
		if err := s.Create(ctx, queuedJob(t, fmt.Sprintf("job-%02d", i))); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	// More workers than jobs, all claiming simultaneously.
	const numWorkers = 80
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		claimed = map[string]string{} // jobID -> workerID that claimed it
	)
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID string) {
			defer wg.Done()
			j, err := s.Claim(ctx, workerID)
			if errors.Is(err, ErrNoJobsQueued) {
				return // expected for the extra workers
			}
			if err != nil {
				t.Errorf("%s claim failed: %v", workerID, err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if prev, dup := claimed[j.ID]; dup {
				t.Errorf("DOUBLE DISPATCH: %s claimed by both %s and %s", j.ID, prev, workerID)
			}
			claimed[j.ID] = workerID
		}(fmt.Sprintf("worker-%02d", w))
	}
	wg.Wait()

	if len(claimed) != numJobs {
		t.Fatalf("want all %d jobs claimed exactly once, got %d distinct", numJobs, len(claimed))
	}
}
