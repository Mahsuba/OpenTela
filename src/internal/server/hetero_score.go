package server

// hetero (OpenTela-Hetero, not upstream): mode "score". After the strict
// filter, keep only the candidates with the most free GPU memory.
// hetero_router.go calls it.

import (
	"opentela/internal/common"
	"opentela/internal/placement"
)

// keepMostFree keeps, in order, the candidates whose best fitting GPU has
// the most free memory. Ties are all kept, so ETH's picker chooses among
// them. best is that amount in MiB. If no candidate has a usable number
// (for example the job needs no GPU), all are tied at -1, so the list
// comes back untouched.
func keepMostFree(candidates []string, job placement.Job, hardware func(id string) (common.HardwareSpec, bool)) (kept []string, best int64) {
	best = -1
	free := make([]int64, len(candidates))
	for i, id := range candidates {
		free[i] = -1
		if hw, found := hardware(id); found {
			free[i] = placement.BestFreeMiB(job, hw)
		}
		if free[i] > best {
			best = free[i]
		}
	}
	for i, id := range candidates {
		if free[i] == best {
			kept = append(kept, id)
		}
	}
	return kept, best
}
