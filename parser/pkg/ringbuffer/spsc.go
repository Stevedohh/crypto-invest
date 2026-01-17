package ringbuffer

import (
	"runtime"
	"sync/atomic"
)

type SPSC[T any] struct {
	_     [64]byte
	head  uint64
	_     [64]byte
	tail  uint64
	_     [64]byte
	mask  uint64
	nodes []T
}

func NewSPSC[T any](size uint64) *SPSC[T] {
	size = nextPowerOfTwo(size)
	return &SPSC[T]{
		nodes: make([]T, size),
		mask:  size - 1,
	}
}

func (rb *SPSC[T]) Push(data T) bool {
	head := atomic.LoadUint64(&rb.head)
	tail := atomic.LoadUint64(&rb.tail)
	if head-tail >= uint64(len(rb.nodes)) {
		return false
	}
	rb.nodes[head&rb.mask] = data
	atomic.StoreUint64(&rb.head, head+1)
	return true
}

func (rb *SPSC[T]) Pop() (T, bool) {
	tail := atomic.LoadUint64(&rb.tail)
	head := atomic.LoadUint64(&rb.head)
	if tail >= head {
		var zero T
		return zero, false
	}
	data := rb.nodes[tail&rb.mask]
	atomic.StoreUint64(&rb.tail, tail+1)
	return data, true
}

func (rb *SPSC[T]) PopBatch(batch []T) int {
	tail := atomic.LoadUint64(&rb.tail)
	head := atomic.LoadUint64(&rb.head)
	available := head - tail
	if available == 0 {
		return 0
	}
	n := min(available, uint64(len(batch)))
	for i := uint64(0); i < n; i++ {
		batch[i] = rb.nodes[(tail+i)&rb.mask]
	}
	atomic.StoreUint64(&rb.tail, tail+n)
	return int(n)
}

func (rb *SPSC[T]) Len() int {
	head := atomic.LoadUint64(&rb.head)
	tail := atomic.LoadUint64(&rb.tail)
	return int(head - tail)
}

func (rb *SPSC[T]) Cap() int {
	return len(rb.nodes)
}

func (rb *SPSC[T]) SpinPush(data T) {
	for !rb.Push(data) {
		runtime.Gosched()
	}
}

func nextPowerOfTwo(n uint64) uint64 {
	if n == 0 {
		return 1
	}
	n--
	n |= n >> 1
	n |= n >> 2
	n |= n >> 4
	n |= n >> 8
	n |= n >> 16
	n |= n >> 32
	return n + 1
}
