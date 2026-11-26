package main

import (
	"context"
	"sync"
)

func merge(ctx context.Context, inputs ...<-chan int) <-chan int {
	out := make(chan int)
	var group sync.WaitGroup

	for _, input := range inputs {
		if input == nil {
			continue
		}
		group.Add(1)
		go func(in <-chan int) {
			defer group.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case value, ok := <-in:
					if !ok {
						return
					}
					select {
					case <-ctx.Done():
						return
					case out <- value:
					}
				}
			}
		}(input)
	}

	go func() {
		group.Wait()
		close(out)
	}()

	return out
}
