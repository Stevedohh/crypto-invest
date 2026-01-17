package ringbuffer

import (
	"runtime"
	"sync/atomic"
)

type MPSC[T any] struct {
	_     [64]byte
	head  uint64
	_     [64]byte
	tail  uint64
	_     [64]byte
	mask  uint64
	nodes []atomic.Pointer[T]
}

func NewMPSC[T any](size uint64) *MPSC[T] {
	size = nextPowerOfTwo(size)
	return &MPSC[T]{
		nodes: make([]atomic.Pointer[T], size),
		mask:  size - 1,
	}
}

func (rb *MPSC[T]) Push(data *T) bool {
	for {
		head := atomic.LoadUint64(&rb.head)
		tail := atomic.LoadUint64(&rb.tail)
		if head-tail >= uint64(len(rb.nodes)) {
			return false
		}
		if atomic.CompareAndSwapUint64(&rb.head, head, head+1) {
			rb.nodes[head&rb.mask].Store(data)
			return true
		}
		runtime.Gosched()
	}
}

func (rb *MPSC[T]) Pop() (*T, bool) {
	tail := atomic.LoadUint64(&rb.tail)
	head := atomic.LoadUint64(&rb.head)
	if tail >= head {
		return nil, false
	}
	data := rb.nodes[tail&rb.mask].Load()
	if data == nil {
		return nil, false
	}
	rb.nodes[tail&rb.mask].Store(nil)
	atomic.StoreUint64(&rb.tail, tail+1)
	return data, true
}

func (rb *MPSC[T]) PopBatch(batch []*T) int {
	tail := atomic.LoadUint64(&rb.tail)
	head := atomic.LoadUint64(&rb.head)
	available := head - tail
	if available == 0 {
		return 0
	}
	n := min(available, uint64(len(batch)))
	count := 0
	for i := uint64(0); i < n; i++ {
		data := rb.nodes[(tail+i)&rb.mask].Load()
		if data == nil {
			break
		}
		batch[count] = data
		rb.nodes[(tail+i)&rb.mask].Store(nil)
		count++
	}
	if count > 0 {
		atomic.StoreUint64(&rb.tail, tail+uint64(count))
	}
	return count
}

func (rb *MPSC[T]) Len() int {
	head := atomic.LoadUint64(&rb.head)
	tail := atomic.LoadUint64(&rb.tail)
	return int(head - tail)
}

func (rb *MPSC[T]) Cap() int {
	return len(rb.nodes)
}

func (rb *MPSC[T]) SpinPush(data *T) {
	for !rb.Push(data) {
		runtime.Gosched()
	}
}
