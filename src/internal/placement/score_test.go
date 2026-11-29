package placement

// hetero (OpenTela-Hetero, not upstream): tests for score.go. Uses the
// nodes from compatibility_test.go.

import (
	"opentela/internal/common"
	"testing"
)

func TestBestFreeMiB(t *testing.T) {
	cases := []struct {
		name string
		job  Job
		node common.HardwareSpec
		want int64
	}{
		{"rtx 8151 - 704", Job{MinFreeMiB: 3000}, rtx5060, 7447},
		{"kaggle: one T4, not both added", Job{MinFreeMiB: 3000}, kaggle, 15360},
		{"cc only still gives memory", Job{MinCC: "8.0"}, rtx5060, 7447},
		{"only the GPU that fits counts", Job{MinCC: "8.0"}, splitGPU, 1000},
		{"too old for the job", Job{MinCC: "8.0"}, kaggle, -1},
		{"not enough room", Job{MinFreeMiB: 10000}, rtx5060, -1},
		{"job needs no GPU", Job{Arch: "amd64"}, rtx5060, -1},
		{"wrong arch", Job{Arch: "arm64", MinFreeMiB: 1}, rtx5060, -1},
		{"used below 0 is not trusted", Job{MinCC: "8.0"}, negUsed, -1},
		{"no GPU", Job{MinFreeMiB: 1}, noGPU, -1},
		{"tool missing", Job{MinFreeMiB: 1}, noTool, -1},
	}
	for _, c := range cases {
		if got := BestFreeMiB(c.job, c.node); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
