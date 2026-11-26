package main

import (
	"context"
	"fmt"
)

func cube(ctx context.Context, in <-chan uint8, out chan<- float64) {
	go func() {
		defer close(out)
		if in == nil {
			return
		}
		for {
			select {
			case <-ctx.Done():
				return
			case value, ok := <-in:
				if !ok {
					return
				}
				number := float64(value)
				result := number * number * number
				select {
				case <-ctx.Done():
					return
				case out <- result:
				}
			}
		}
	}()
}

func main() {
	in := make(chan uint8)
	out := make(chan float64)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cube(ctx, in, out)

	go func() {
		defer close(in)
		for _, value := range []uint8{0, 1, 2, 5, 255} {
			in <- value
		}
	}()

	for result := range out {
		fmt.Println(result)
	}
}
