package main

import (
	"context"
	"math/rand/v2"
)

func sequenceRand(seed1, seed2 uint64) *rand.Rand {
	// The task needs a reproducible sequence. crypto/rand cannot be seeded for the tests.
	return rand.New(rand.NewPCG(seed1, seed2)) //nolint:gosec // G404: reproducible exercise sequence, not a cryptographic secret
}

func randomNumbers(ctx context.Context, r *rand.Rand) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			value := r.IntN(100)
			select {
			case <-ctx.Done():
				return
			case out <- value:
				if ctx.Err() != nil {
					return
				}
			}
		}
	}()

	return out
}
