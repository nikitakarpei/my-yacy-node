package vault

import "sync"

type operations struct {
	guard   sync.Mutex
	running sync.WaitGroup
	closed  bool
}

func (o *operations) begin() bool {
	o.guard.Lock()
	defer o.guard.Unlock()

	if o.closed {
		return false
	}
	o.running.Add(1)

	return true
}

func (o *operations) end() { o.running.Done() }

func (o *operations) close() (wasOpen bool) {
	o.guard.Lock()
	wasOpen = !o.closed
	o.closed = true
	o.guard.Unlock()

	o.running.Wait()

	return wasOpen
}
