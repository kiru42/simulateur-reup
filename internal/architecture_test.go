// Package internal_test checks the dependency rule of the layers: the
// domain depends on nothing, the use cases on the domain only, and the
// adapters never the other way round.
package internal_test

import (
	"go/build"
	"path/filepath"
	"strings"
	"testing"
)

const module = "github.com/kiru42/simulateur-reup/"

func stdlib(imp string) bool { return !strings.Contains(strings.Split(imp, "/")[0], ".") }

func imports(t *testing.T, dir string) []string {
	t.Helper()
	pkg, err := build.ImportDir(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	return pkg.Imports
}

func TestDependencyRule(t *testing.T) {
	rules := map[string]func(string) bool{
		// Only the standard library: no dot in the first path element.
		"domain": stdlib,
		"app": func(imp string) bool {
			return imp == module+"internal/domain" || stdlib(imp)
		},
	}
	for dir, allowed := range rules {
		for _, imp := range imports(t, dir) {
			if !allowed(imp) {
				t.Errorf("%s imports %s", dir, imp)
			}
		}
	}
	adapters, _ := filepath.Glob("adapters/*")
	for _, dir := range adapters {
		for _, imp := range imports(t, dir) {
			if imp == module+"internal/adapters/web" {
				t.Errorf("%s imports the web adapter", dir)
			}
		}
	}
}
