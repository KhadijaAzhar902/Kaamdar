package db

import (
	"context"
	"sync"
	"testing"

	"kaamdar/internal/testdb"
)

func TestApplyFromManyProcessesAtOnce(t *testing.T) {
	pool := testdb.New(t)
	migrations := []Migration{{Version: 1, Name: "0001_once.sql", SQL: "CREATE TABLE once (id int)"}}
	var wg sync.WaitGroup
	errs := make(chan error, 6)
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := Apply(context.Background(), pool, migrations)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
}
