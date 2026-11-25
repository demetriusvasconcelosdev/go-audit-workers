package main

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"sync"
)

func audit(files []string, n int) Counts {
	if n < 2 {
		return sequential(files)
	}
	jobs := make(chan string)
	results := make(chan Counts)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			for f := range jobs {
				results <- read(f)
			}
		})
	}
	go func() {
		for _, f := range files {
			jobs <- f
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()
	out := Counts{}
	for m := range results {
		out.merge(m)
	}
	return out
}
func main() {
	n := flag.Int("workers", 4, "reader count")
	flag.Parse()
	files, _ := filepath.Glob("logs/*.json")
	json.NewEncoder(os.Stdout).Encode(audit(files, *n))
}
