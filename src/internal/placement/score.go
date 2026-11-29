package placement

// hetero (OpenTela-Hetero, not upstream): numbers for mode "score". Among
// the nodes that can run a job, the router keeps the most free GPU memory.

import "opentela/internal/common"

// NeedsGPU says whether the job asks for a GPU at all.
func NeedsGPU(job Job) bool {
	return job.MinCC != "" || job.MinFreeMiB > 0
}

// BestFreeMiB is the most free memory, in MiB, on one GPU of node that
// meets every need of job. It is -1 if the node cannot run the job, if the
// job needs no GPU, or if no usable number exists. A GPU that is free but
// too old for the job does not count.
func BestFreeMiB(job Job, node common.HardwareSpec) int64 {
	best := int64(-1)
	if ok, _ := Compatible(job, node); !ok || !NeedsGPU(job) {
		return best
	}
	for _, g := range node.GPUs {
		free := g.TotalMemory - g.UsedMemory
		if gpuFits(job, g) && g.UsedMemory >= 0 && free > best {
			best = free
		}
	}
	return best
}
