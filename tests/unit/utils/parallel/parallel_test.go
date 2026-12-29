package parallel_test

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"jfmo/internal/utils/parallel"
)

// The first item takes the longest, and its result still comes first.
func TestMap_KeepsTheOrderOfTheItemsWithinItsSlots(t *testing.T) {
	var inside, peak atomic.Int32

	got := parallel.Map([]int{30, 10, 5, 1}, 2, func(wait int) int {
		now := inside.Add(1)
		for seen := peak.Load(); now > seen && !peak.CompareAndSwap(seen, now); seen = peak.Load() {
		}
		time.Sleep(time.Duration(wait) * time.Millisecond)
		inside.Add(-1)
		return wait
	})
	if !slices.Equal(got, []int{30, 10, 5, 1}) || peak.Load() != 2 {
		t.Errorf("Map() = %v, %d at once", got, peak.Load())
	}
}

// The first item is reported while the second is still being done.
func TestStream_ReportsAnItemBeforeTheLaterOnesAreDone(t *testing.T) {
	var (
		reported = make(chan struct{})
		got      []int
	)

	parallel.Stream([]int{1, 2}, 2, func(item int) int {
		if item == 2 {
			select {
			case <-reported:
			case <-time.After(5 * time.Second):
				item = 0
			}
		}
		return item
	}, func(result int) {
		got = append(got, result)
		if result == 1 {
			close(reported)
		}
	})
	if !slices.Equal(got, []int{1, 2}) {
		t.Errorf("Stream() reported %v", got)
	}
}
