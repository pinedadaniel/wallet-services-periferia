package idgen

import (
	"sync"
	"testing"
)

func TestSequenceStartsAtOneAndIncrements(t *testing.T) {
	seq := NewSequence("acc")

	for _, want := range []string{"acc_1", "acc_2", "acc_3"} {
		if got := seq.NextID(); got != want {
			t.Fatalf("NextID() = %q, want %q", got, want)
		}
	}
}

func TestSequenceIsUniqueUnderConcurrency(t *testing.T) {
	const workers, perWorker = 16, 500

	seq := NewSequence("trf")
	ids := make(chan string, workers*perWorker)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range perWorker {
				ids <- seq.NextID()
			}
		}()
	}
	wg.Wait()
	close(ids)

	seen := make(map[string]struct{}, workers*perWorker)
	for id := range ids {
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate id %q", id)
		}
		seen[id] = struct{}{}
	}
	if len(seen) != workers*perWorker {
		t.Errorf("generated %d ids, want %d", len(seen), workers*perWorker)
	}
}
