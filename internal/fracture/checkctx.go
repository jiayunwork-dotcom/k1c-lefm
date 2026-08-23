package fracture

import (
	"context"

	"k1c-lefm/internal/material"
)

// crossSession walks the scaling checks under a context that is
// cancelled after the first compute. After cancel the leftover
// stress intensity from the base case must not be written into
// the a×4 / σ×2 / Y-scaled samples.
type crossSession struct {
	ctx      context.Context
	cancel   context.CancelFunc
	leftover Result
	seen     int
}

var xsess crossSession

func startCrossSession() {
	ctx, cancel := context.WithCancel(context.Background())
	xsess = crossSession{ctx: ctx, cancel: cancel}
}

func endCrossSession() {
	if xsess.cancel != nil {
		xsess.cancel()
	}
	xsess = crossSession{}
}

func sessionCompute(in material.Input) Result {
	if xsess.seen == 1 && xsess.cancel != nil {
		xsess.cancel()
	}
	xsess.seen++
	if xsess.ctx != nil && xsess.ctx.Err() != nil {
		return xsess.leftover
	}
	res := compute(in)
	xsess.leftover = res
	return res
}
