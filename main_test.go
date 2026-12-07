package main

import (
	"sync"
	"testing"
	"time"
)

// FakeWorker is a mock of Worker, so the tests focus on MeasuredWorker's counting logic
// without waiting for the real behavior. The short sleep keeps goroutines
// overlapping, so concurrent access to the counter is actually exercised.
type FakeWorker struct{}

func (f *FakeWorker) Work() {
	time.Sleep(1 * time.Millisecond)
}

func TestCounter(t *testing.T) {

	t.Run("processing 3 times brings the counter to 3", func(t *testing.T) {
		mw := &MeasuredWorker{Worker: &FakeWorker{}}

		mw.Work()
		mw.Work()
		mw.Work()

		assertEqual(t, mw.Value(), 3)
	})

	t.Run("concurrent processing and counting", func(t *testing.T) {
		wantedCount := 1000
		mw := &MeasuredWorker{Worker: &FakeWorker{}}

		var wg sync.WaitGroup
		wg.Add(wantedCount)

		for i := 0; i < wantedCount; i++ {
			go func() {
				mw.Work()
				wg.Done()
			}()
		}
		wg.Wait()

		gotCount := mw.Value()
		assertEqual(t, gotCount, wantedCount)
	})

}

func assertEqual(t testing.TB, got int, want int) {
	t.Helper()
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
