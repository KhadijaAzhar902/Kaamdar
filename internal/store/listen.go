package store

import "context"

// channel carries the name of the queue that received a job.
const channel = "kaamdar_jobs"

// Listen calls added for every new job until ctx ends. It only makes workers
// faster: a lost notification is made up for by polling.
func (s *Store) Listen(ctx context.Context, added func(queue string)) error {
	conn, err := s.db.Acquire(ctx)
	if err != nil {
		return err
	}
	// The connection keeps listening, so it must not go back into the pool
	raw := conn.Hijack()
	defer func() { _ = raw.Close(context.WithoutCancel(ctx)) }()
	if _, err := raw.Exec(ctx, "LISTEN "+channel); err != nil {
		return err
	}
	added("")
	for {
		n, err := raw.WaitForNotification(ctx)
		if err != nil {
			return err
		}
		added(n.Payload)
	}
}
