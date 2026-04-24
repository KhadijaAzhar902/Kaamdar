package config

import (
	"strings"
	"testing"
)

func TestLogger(t *testing.T) {
	env := map[string]string{"KAAMDAR_LOG_FORMAT": "json", "KAAMDAR_LOG_LEVEL": "warn"}
	var out strings.Builder
	log, err := Logger(func(k string) string { return env[k] }, &out)
	if err != nil {
		t.Fatal(err)
	}
	log.Info("hidden")
	log.Warn("shown", "job", 7)
	if got := out.String(); strings.Contains(got, "hidden") || !strings.Contains(got, `"msg":"shown","job":7`) {
		t.Errorf("%q", got)
	}
	for key, bad := range map[string]string{"KAAMDAR_LOG_FORMAT": "xml", "KAAMDAR_LOG_LEVEL": "loud"} {
		if _, err := Logger(func(k string) string {
			if k == key {
				return bad
			}
			return ""
		}, &out); err == nil {
			t.Errorf("%s=%s was accepted", key, bad)
		}
	}
}
