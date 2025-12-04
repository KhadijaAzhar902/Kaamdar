package web

import (
	"context"
	"strings"
	"testing"
	_ "time/tzdata"

	"kaamdar/internal/store"
)

func TestSchedulesPage(t *testing.T) {
	server, s := newServer(t)
	h := server.Handler()
	if _, err := s.PutSchedule(context.Background(), store.Schedule{Name: "daily", Cron: "0 9 * * *", Kind: "report"}); err != nil {
		t.Fatal(err)
	}
	if code, body := get(t, h, "/schedules"); code != 200 || !strings.Contains(body, "<td>daily</td>") {
		t.Errorf("%d %s", code, body)
	}
	for path, want := range map[string]int{"/schedules/daily/run": 303, "/schedules/nothing/run": 404} {
		if code := post(t, h, path, "same-origin"); code != want {
			t.Errorf("%s: %d", path, code)
		}
	}
}
