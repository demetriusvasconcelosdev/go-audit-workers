package main

import (
	"encoding/json"
	"os"
)

type Counts map[string]int

func read(path string) Counts {
	var events []struct {
		Type string `json:"type"`
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &events) != nil {
		return Counts{"_errors": 1}
	}
	out := Counts{}
	for _, v := range events {
		out[v.Type]++
	}
	return out
}
func (c Counts) merge(m Counts) {
	for k, n := range m {
		c[k] += n
	}
}
func sequential(files []string) Counts {
	out := Counts{}
	for _, f := range files {
		out.merge(read(f))
	}
	return out
}
