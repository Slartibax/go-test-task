package main

import (
	"context"
	"testing"
	"time"
)

func TestWaitBlocksUntilDone(t *testing.T) {
	group := newWaitGroup()
	group.Add(1)

	finished := make(chan struct{})
	go func() {
		group.Wait()
		close(finished)
	}()

	short, cancelShort := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancelShort()
	select {
	case <-finished:
		t.Fatal("Wait returned before Done")
	case <-short.Done():
	}

	group.Done()

	long, cancelLong := context.WithTimeout(t.Context(), time.Second)
	defer cancelLong()
	select {
	case <-finished:
	case <-long.Done():
		t.Fatal("Wait did not return after Done")
	}
}

func TestWaitWaitsForManyDones(t *testing.T) {
	group := newWaitGroup()
	const workers = 100
	group.Add(workers)
	for range workers {
		go group.Done()
	}

	finished := make(chan struct{})
	go func() {
		group.Wait()
		close(finished)
	}()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	select {
	case <-finished:
	case <-ctx.Done():
		t.Fatal("Wait did not return after all Done calls")
	}
}

func TestDoneReleasesAllWaiters(t *testing.T) {
	group := newWaitGroup()
	group.Add(1)

	const waiters = 5
	finished := make(chan struct{}, waiters)
	for range waiters {
		go func() {
			group.Wait()
			finished <- struct{}{}
		}()
	}
	group.Done()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	for range waiters {
		select {
		case <-finished:
		case <-ctx.Done():
			t.Fatal("not all waiters returned")
		}
	}
}

func TestWaitGroupCanBeReused(t *testing.T) {
	group := newWaitGroup()
	group.Add(1)
	group.Done()
	group.Wait()

	group.Add(1)
	select {
	case <-group.wait:
		t.Fatal("generation channel closed before the second Done")
	default:
	}
	group.Done()
	group.Wait()
}

func TestNegativeCounterPanics(t *testing.T) {
	tests := []struct {
		name string
		call func(*WaitGroup)
	}{
		{name: "done", call: (*WaitGroup).Done},
		{name: "add", call: func(group *WaitGroup) { group.Add(-1) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			tt.call(newWaitGroup())
		})
	}
}

func TestZeroCounterDoesNotBlock(t *testing.T) {
	group := newWaitGroup()
	finished := make(chan struct{})
	go func() {
		group.Add(0)
		group.Wait()
		close(finished)
	}()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	select {
	case <-finished:
	case <-ctx.Done():
		t.Fatal("Wait blocked on a zero counter")
	}
}
