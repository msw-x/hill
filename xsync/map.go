package xsync

import (
	"sync"

	"golang.org/x/exp/constraints"
)

type Map[K constraints.Ordered, V any] struct {
	m map[K]V
	x sync.RWMutex
}

func NewMap[K constraints.Ordered, V any]() *Map[K, V] {
	o := new(Map[K, V])
	o.Clear()
	return o
}

// RWLock

func (o *Map[K, V]) Add(k K, v V) {
	o.x.Lock()
	defer o.x.Unlock()
	o.m[k] = v
}

func (o *Map[K, V]) Swap(k K, v V) (old V, ok bool) {
	o.x.Lock()
	defer o.x.Unlock()
	old, ok = o.m[k]
	o.m[k] = v
	return
}

func (o *Map[K, V]) Update(k K, f func(*V)) {
	o.x.Lock()
	defer o.x.Unlock()
	v := o.m[k]
	f(&v)
	o.m[k] = v
}

func (o *Map[K, V]) Eject(k K) (v V, ok bool) {
	o.x.Lock()
	defer o.x.Unlock()
	v, ok = o.m[k]
	delete(o.m, k)
	return
}

func (o *Map[K, V]) Delete(k K) {
	o.x.Lock()
	defer o.x.Unlock()
	delete(o.m, k)
}

func (o *Map[K, V]) Clear() {
	o.x.Lock()
	defer o.x.Unlock()
	o.m = make(map[K]V)
}

func (o *Map[K, V]) Modify(f func(map[K]V)) {
	o.x.Lock()
	defer o.x.Unlock()
	f(o.m)
}

// RLock

func (o *Map[K, V]) Size() int {
	o.x.RLock()
	defer o.x.RUnlock()
	return len(o.m)
}

func (o *Map[K, V]) Get(k K) (v V, ok bool) {
	o.x.RLock()
	defer o.x.RUnlock()
	v, ok = o.m[k]
	return
}

func (o *Map[K, V]) Read(f func(func(K) (V, bool))) {
	o.x.RLock()
	defer o.x.RUnlock()
	get := func(k K) (v V, ok bool) {
		v, ok = o.m[k]
		return
	}
	f(get)
	return
}

func (o *Map[K, V]) Range(f func(K, V) bool) {
	o.x.RLock()
	defer o.x.RUnlock()
	for k, v := range o.m {
		if !f(k, v) {
			break
		}
	}
}

func (o *Map[K, V]) ForEach(f func(K, V)) {
	o.Range(func(k K, v V) bool {
		f(k, v)
		return true
	})
}
