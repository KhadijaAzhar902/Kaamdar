package worker

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	"kaamdar/internal/store"
)

// NewID makes a name that tells an operator where a worker runs.
func NewID() string {
	host, err := os.Hostname()
	if err != nil {
		host = "unknown"
	}
	random := make([]byte, 3)
	_, _ = rand.Read(random)
	return fmt.Sprintf("%s-%d-%s", host, os.Getpid(), hex.EncodeToString(random))
}

func (w *Worker) id() string {
	w.once.Do(func() {
		if w.ID == "" {
			w.ID = NewID()
		}
	})
	return w.ID
}

func (w *Worker) lease() time.Duration {
	if w.Lease <= 0 {
		return store.DefaultLease
	}
	return w.Lease
}
