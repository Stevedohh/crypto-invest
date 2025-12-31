package ringbuffer

import (
	"runtime"
	"sync"
	"testing"
)

func TestSPSC_PushPop(t *testing.T) {
	rb := NewSPSC[int](8)

	for i := 0; i < 8; i++ {
		if !rb.Push(i) {
			t.Fatalf("push %d failed", i)
		}
	}

	if rb.Push(100) {
		t.Fatal("push should fail when full")
	}

	for i := 0; i < 8; i++ {
		val, ok := rb.Pop()
		if !ok {
			t.Fatalf("pop %d failed", i)
		}
		if val != i {
			t.Fatalf("expected %d, got %d", i, val)
		}
	}

	_, ok := rb.Pop()
	if ok {
		t.Fatal("pop should fail when empty")
	}
}

func TestSPSC_PopBatch(t *testing.T) {
	rb := NewSPSC[int](16)

	for i := 0; i < 10; i++ {
		rb.Push(i)
	}

	batch := make([]int, 5)
	n := rb.PopBatch(batch)
	if n != 5 {
		t.Fatalf("expected 5, got %d", n)
	}

	for i := 0; i < 5; i++ {
		if batch[i] != i {
			t.Fatalf("expected %d, got %d", i, batch[i])
		}
	}

	n = rb.PopBatch(batch)
	if n != 5 {
		t.Fatalf("expected 5, got %d", n)
	}

	for i := 0; i < 5; i++ {
		if batch[i] != i+5 {
			t.Fatalf("expected %d, got %d", i+5, batch[i])
		}
	}
}

func TestSPSC_Concurrent(t *testing.T) {
	rb := NewSPSC[int](1024)
	count := 100000

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < count; i++ {
			rb.SpinPush(i)
		}
	}()

	received := make([]int, 0, count)
	go func() {
		defer wg.Done()
		for len(received) < count {
			val, ok := rb.Pop()
			if ok {
				received = append(received, val)
			} else {
				runtime.Gosched()
			}
		}
	}()

	wg.Wait()

	for i := 0; i < count; i++ {
		if received[i] != i {
			t.Fatalf("expected %d, got %d at index %d", i, received[i], i)
		}
	}
}

func BenchmarkSPSC_PushPop(b *testing.B) {
	rb := NewSPSC[int](1024 * 1024)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rb.Push(i)
		rb.Pop()
	}
}

func BenchmarkSPSC_Concurrent(b *testing.B) {
	rb := NewSPSC[int](1024 * 1024)
	b.ResetTimer()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < b.N; i++ {
			rb.SpinPush(i)
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < b.N; i++ {
			for {
				_, ok := rb.Pop()
				if ok {
					break
				}
				runtime.Gosched()
			}
		}
	}()

	wg.Wait()
}

func BenchmarkChannel(b *testing.B) {
	ch := make(chan int, 1024*1024)
	b.ResetTimer()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < b.N; i++ {
			ch <- i
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < b.N; i++ {
			<-ch
		}
	}()

	wg.Wait()
}
