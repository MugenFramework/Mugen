package agent

import (
	"sync"
	"testing"
)

func TestJobQueueConcurrentAppend(t *testing.T) {
	a := &Agent{NameID: "a1", Info: &AgentInfo{}}
	const n = 64
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			a.AddJobToQueue(Job{TaskID: "t", RequestID: uint32(i)})
		}()
	}
	wg.Wait()
	if got := len(a.QueuedJobsSnapshot()); got != n {
		t.Fatalf("queued jobs = %d, want %d", got, n)
	}
}