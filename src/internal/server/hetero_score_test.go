package server

// hetero (OpenTela-Hetero, not upstream): tests for hetero_score.go and
// the "score" mode name. Uses heteroTable from hetero_placement_test.go.

import (
	"opentela/internal/common"
	"opentela/internal/placement"
	"reflect"
	"testing"
)

func TestHeteroModeScore(t *testing.T) {
	for _, in := range []string{"score", " Score "} {
		if got, err := heteroMode(in); err != nil || got != "score" {
			t.Errorf("heteroMode(%q) = %q, %v; want score", in, got, err)
		}
	}
	if _, err := heteroMode("scor"); err == nil {
		t.Errorf("heteroMode(scor): want an error")
	}
}

func TestKeepMostFree(t *testing.T) {
	two := map[string]common.HardwareSpec{"t4a": heteroTable["t4"], "t4b": heteroTable["t4"], "rtx": heteroTable["rtx"]}
	look := func(id string) (common.HardwareSpec, bool) { hw, ok := two[id]; return hw, ok }
	cases := []struct {
		name     string
		in       []string
		job      placement.Job
		wantKept []string
		wantBest int64
	}{
		{"t4 has more room", []string{"rtx", "t4a"}, placement.Job{MinFreeMiB: 3000}, []string{"t4a"}, 15360},
		{"tie: both kept, in order", []string{"t4b", "rtx", "t4a"}, placement.Job{MinFreeMiB: 3000}, []string{"t4b", "t4a"}, 15360},
		{"only rtx is new enough", []string{"t4a", "rtx"}, placement.Job{MinCC: "8.0"}, []string{"rtx"}, 7447},
		{"no GPU need: untouched", []string{"t4a", "rtx"}, placement.Job{Arch: "amd64"}, []string{"t4a", "rtx"}, -1},
		{"nobody known: untouched", []string{"gone"}, placement.Job{MinFreeMiB: 1}, []string{"gone"}, -1},
	}
	for _, c := range cases {
		kept, best := keepMostFree(c.in, c.job, look)
		if !reflect.DeepEqual(kept, c.wantKept) || best != c.wantBest {
			t.Errorf("%s: got %v %d; want %v %d", c.name, kept, best, c.wantKept, c.wantBest)
		}
	}
}
