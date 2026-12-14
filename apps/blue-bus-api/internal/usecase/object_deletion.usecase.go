package usecase

import (
	"context"
	"time"
)

// Object deletion limits: at most ObjectDeletionBatch rows are claimed per
// tick and deleted one after another, each delete bounded by
// ObjectDeleteTimeout. A row is never given up (a removed image must not
// stay public): from ObjectDeletionMaxAttempts claims on, every failure is
// logged at error and retried at the last backoff step. ObjectDeletionLease
// must exceed
// ObjectDeletionBatch*ObjectDeleteTimeout so a claimed row stays leased until
// the whole batch is done.
const (
	ObjectDeletionBatch       = 20
	ObjectDeleteTimeout       = 10 * time.Second
	ObjectDeletionLease       = 5 * time.Minute
	ObjectDeletionMaxAttempts = 10
	ObjectDeletionPoll        = 5 * time.Second
)

// ObjectDeletionBackoff is the wait before retry after the attempts-th failed
// try, indexed by min(attempts-1, len-1).
var ObjectDeletionBackoff = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour}

// ObjectDeletionUsecase drains the object_deletions queue.
type ObjectDeletionUsecase interface {
	// DeleteDue claims due rows and deletes each stored object with no
	// transaction open. A key still linked to a bus image is kept and its
	// row dropped. A failing row is retried with a backoff and never blocks
	// the others. It returns how many rows were removed from the queue.
	DeleteDue(ctx context.Context) (int, error)
}
