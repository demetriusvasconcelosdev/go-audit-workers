package main

import (
	"encoding/json"
	"flag"
	"go-audit-workers/internal/audit"
	"go-audit-workers/internal/logfile"
	"os"
	"path/filepath"
)

func process(files []string, n int) audit.Counts { return audit.Run(files, n, logfile.Read) }
func main() {
	n := flag.Int("workers", 4, "reader count")
	flag.Parse()
	files, _ := filepath.Glob("logs/*.json")
	json.NewEncoder(os.Stdout).Encode(process(files, *n))
}
