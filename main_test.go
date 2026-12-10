package main

import "go-audit-workers/internal/audit"

import (
	"os"
	"reflect"
	"testing"
)

func TestAudit(t *testing.T) {
	path := t.TempDir() + "/batch.json"
	if err := os.WriteFile(path, []byte(`[{"type":"login"},{"type":"login"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1, 2, 8, 32} {
		got := process([]string{path, path, "missing"}, n)
		if !reflect.DeepEqual(got, audit.Counts{"login": 4, "_errors": 1}) {
			t.Fatal(n, got)
		}
	}
}
