package sqlite

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestQueryParameters enforces the two rules of queries/*.sql that sqlc
// doesn't check: breaking either makes it bind the wrong values, silently.
func TestQueryParameters(t *testing.T) {
	files, err := filepath.Glob("queries/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatal("no queries", err)
	}
	comment := regexp.MustCompile(`--[^\n]*`)
	param := regexp.MustCompile(`\?|sqlc\.arg\(|sqlc\.slice\(`)
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, query := range strings.Split(string(src), "-- name: ")[1:] {
			name := strings.Fields(query)[0]
			params := param.FindAllString(comment.ReplaceAllString(query, ""), -1)
			mixed, sliced := false, false
			for i, p := range params {
				if p == "?" && strings.Contains(strings.Join(params, " "), "sqlc.") {
					mixed = true
				}
				if p == "sqlc.slice(" {
					sliced = true
				} else if sliced && i > 0 {
					t.Errorf("%s: %s has a parameter after its sqlc.slice", file, name)
				}
			}
			if mixed {
				t.Errorf("%s: %s mixes ? and sqlc.arg", file, name)
			}
		}
	}
}
