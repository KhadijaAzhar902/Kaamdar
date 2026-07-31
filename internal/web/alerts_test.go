package web

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The alert rules name metrics by hand. This keeps them pointing at metrics
// that exist, so a rename cannot silently turn an alert off.
func TestAlertRulesUseRealMetrics(t *testing.T) {
	rules, err := os.ReadFile("../../deploy/prometheus/alerts.yaml")
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{"up": true}
	for _, file := range []string{"metrics.go", "../worker/metrics.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`# TYPE (kaamdar_\w+)`).FindAllStringSubmatch(string(src), -1) {
			known[m[1]] = true
		}
	}
	text := string(rules)
	if strings.Contains(text, "\t") {
		t.Error("YAML must not contain tabs")
	}
	if a, e := strings.Count(text, "- alert:"), strings.Count(text, "expr:"); a == 0 || a != e {
		t.Errorf("%d alerts, %d expressions", a, e)
	}
	used := regexp.MustCompile(`\bkaamdar_\w+`).FindAllString(text, -1)
	for _, name := range used {
		base := name
		for _, suffix := range []string{"_bucket", "_sum", "_count"} {
			base = strings.TrimSuffix(base, suffix)
		}
		if !known[base] {
			t.Errorf("the rules use %s, which no server or worker reports", name)
		}
	}
	if len(used) < 5 {
		t.Errorf("only %d metrics found in the rules", len(used))
	}
}
