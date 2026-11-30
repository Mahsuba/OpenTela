package server

// hetero (OpenTela-Hetero, not upstream): time of the strict filter for
// one request with 2, 10, 100 and 1000 providers in ETH's real node table
// (half rtx, half t4 from heteroTable). Only the rtx half fits the job.
// CGO_ENABLED=0 go test -run '^$' -bench HeteroFilter ./internal/server/

import (
	"encoding/json"
	"fmt"
	"opentela/internal/placement"
	"opentela/internal/protocol"
	"testing"

	ds "github.com/ipfs/go-datastore"
	"github.com/spf13/viper"
)

func BenchmarkHeteroFilter(b *testing.B) {
	viper.Set("security.require_signed_binary", false)
	b.Cleanup(resetNodeTableForTest)
	job := placement.Job{MinCC: "8.0", MinFreeMiB: 3000}
	for _, n := range []int{2, 10, 100, 1000} {
		resetNodeTableForTest()
		ids := make([]string, n)
		for i := range ids {
			ids[i] = fmt.Sprintf("node%04d", i)
			hw := heteroTable[[]string{"rtx", "t4"}[i%2]]
			body, _ := json.Marshal(protocol.Peer{ID: ids[i], Connected: true, Hardware: hw})
			protocol.UpdateNodeTableHook(ds.NewKey(ids[i]), body)
		}
		if kept, refused := filterByHardware(ids, job, peerHardware); len(kept) != n/2 || len(refused) != n/2 {
			b.Fatalf("%d nodes: kept %d, refused %d; want half each", n, len(kept), len(refused))
		}
		b.Run(fmt.Sprintf("nodes=%d", n), func(b *testing.B) {
			for b.Loop() {
				filterByHardware(ids, job, peerHardware)
			}
		})
	}
}
