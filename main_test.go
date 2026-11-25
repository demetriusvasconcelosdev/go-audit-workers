package main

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
		got := audit([]string{path, path, "missing"}, n)
		if !reflect.DeepEqual(got, Counts{"login": 4, "_errors": 1}) {
			t.Fatal(n, got)
		}
	}
}
