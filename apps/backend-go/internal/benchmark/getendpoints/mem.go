package getendpoints

import (
	"os"
	"strconv"
	"strings"
)

// ContainerMemMiB reads cgroup memory usage when running inside Docker (optional metric).
func ContainerMemMiB() *float64 {
	for _, p := range []string{
		"/sys/fs/cgroup/memory.current",
		"/sys/fs/cgroup/memory/memory.usage_in_bytes",
	} {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		raw := strings.Fields(string(b))
		if len(raw) == 0 {
			continue
		}
		n, err := strconv.ParseInt(raw[0], 10, 64)
		if err != nil {
			continue
		}
		v := float64(n) / (1024 * 1024)
		return &v
	}
	return nil
}
