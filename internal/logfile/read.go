package logfile

import "go-audit-workers/internal/audit"

import (
	"encoding/json"
	"os"
)

func Read(path string) audit.Counts {
	var events []struct {
		Type string `json:"type"`
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &events) != nil {
		return audit.Counts{"_errors": 1}
	}
	out := audit.Counts{}
	for _, v := range events {
		out[v.Type]++
	}
	return out
}
