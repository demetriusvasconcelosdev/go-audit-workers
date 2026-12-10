package audit

import "sync"

func Run(files []string, n int, read func(string) Counts) Counts {
	if n < 2 {
		out := Counts{}
		for _, f := range files {
			out.merge(read(f))
		}
		return out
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
