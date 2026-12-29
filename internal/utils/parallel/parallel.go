// Package parallel does the same work on many items at once. It is how all of jfmo does so.
package parallel

// Map does each item, at most slots at once, and returns the results in the order of the items.
func Map[Item, Result any](items []Item, slots int, do func(Item) Result) []Result {
	results := make([]Result, 0, len(items))

	Stream(items, slots, do, func(result Result) { results = append(results, result) })
	return results
}

// Stream does each item, at most slots at once, and reports each result as soon as it and those
// before it are done. report runs on the caller's goroutine, one result at a time.
func Stream[Item, Result any](items []Item, slots int, do func(Item) Result, report func(Result)) {
	// One channel per item: reading them in order gives the results in order, whichever ends first.
	done := make([]chan Result, len(items))
	for i := range done {
		done[i] = make(chan Result, 1)
	}
	// Apart from the caller, so it reports while the later items wait for a slot.
	go func() {
		taken := make(chan struct{}, slots)
		for i, item := range items {
			taken <- struct{}{}
			go func() {
				defer func() { <-taken }()
				done[i] <- do(item)
			}()
		}
	}()
	for _, result := range done {
		report(<-result)
	}
}
