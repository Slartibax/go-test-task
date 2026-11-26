package main

// WaitGroup waits until its counter returns to zero.
// The zero value is not usable: newWaitGroup puts the semaphore token in place.
type WaitGroup struct {
	mu    chan struct{}
	count int
	wait  chan struct{}
}

func newWaitGroup() *WaitGroup {
	mu := make(chan struct{}, 1)
	mu <- struct{}{}
	return &WaitGroup{
		mu:   mu,
		wait: make(chan struct{}),
	}
}

func (w *WaitGroup) lock() {
	<-w.mu
}

func (w *WaitGroup) unlock() {
	w.mu <- struct{}{}
}

// Add changes the counter. A negative result panics.
func (w *WaitGroup) Add(delta int) {
	w.lock()
	defer w.unlock()

	next := w.count + delta
	if next < 0 {
		panic("negative WaitGroup counter")
	}
	if w.count == 0 && next > 0 {
		w.wait = make(chan struct{})
	}
	previous := w.count
	w.count = next
	if previous > 0 && next == 0 {
		close(w.wait)
	}
}

// Done decrements the counter by one.
func (w *WaitGroup) Done() {
	w.Add(-1)
}

// Wait returns when the counter is zero.
func (w *WaitGroup) Wait() {
	w.lock()
	if w.count == 0 {
		w.unlock()
		return
	}
	wait := w.wait
	w.unlock()
	<-wait
}
