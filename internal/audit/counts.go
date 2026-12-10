package audit

type Counts map[string]int

func (c Counts) merge(m Counts) {
	for k, n := range m {
		c[k] += n
	}
}
