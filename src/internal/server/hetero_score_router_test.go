package server

// hetero (OpenTela-Hetero, not upstream): mode "score" with ETH's real
// node table. Uses heteroSetup and heteroFilterOnly from
// hetero_router_test.go.

import (
	"reflect"
	"testing"
)

func TestHeteroScoreKeepsMostFree(t *testing.T) {
	heteroSetup(t, "score")
	cases := []struct {
		needs []string
		want  []string
	}{
		{[]string{needMinFreeHeader, "3000"}, []string{"t4"}},
		{[]string{needMinCCHeader, "8.0"}, []string{"rtx"}},
		{[]string{needArchHeader, "amd64"}, []string{"rtx", "t4"}},
		{nil, []string{"rtx", "t4"}},
	}
	for _, c := range cases {
		kept, ok, body := heteroFilterOnly(t, []string{"rtx", "t4"}, c.needs...)
		if !ok || !reflect.DeepEqual(kept, c.want) || body != "" {
			t.Errorf("needs %v: got %v %v %q; want %v", c.needs, kept, ok, body, c.want)
		}
	}
}

func TestHeteroStrictDoesNotScore(t *testing.T) {
	heteroSetup(t, "strict")
	kept, ok, body := heteroFilterOnly(t, []string{"rtx", "t4"}, needMinFreeHeader, "3000")
	if !ok || !reflect.DeepEqual(kept, []string{"rtx", "t4"}) || body != "" {
		t.Fatalf("got %v %v %q", kept, ok, body)
	}
}
