package testlib

import "sync"

type container interface {
	stop() error
}

// lazyContainer caches startup with sync.OnceValues.
//
// Stop it once, after all users and their fixtures have finished.
type lazyContainer[T container] struct {
	startFunc func() (T, error)
	stopFunc  func() error
}

func newLazyContainer[T container](start func() (T, error)) *lazyContainer[T] {
	r := &lazyContainer[T]{}
	r.startFunc = sync.OnceValues(func() (T, error) {
		c, err := start()
		if err == nil {
			r.stopFunc = c.stop
		}
		return c, err
	})
	return r
}

func (r *lazyContainer[T]) get() (T, error) {
	return r.startFunc()
}

func (r *lazyContainer[T]) stop() error {
	if r.stopFunc != nil {
		return r.stopFunc()
	}
	return nil
}
