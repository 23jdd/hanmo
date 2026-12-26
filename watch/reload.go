package watch

import "context"

// Result contains one completed compilation, whether successful or not.
type Result[T any] struct {
	Value T
	Err   error
}

// Reload performs the initial compilation and then recompiles after each
// debounced change. Work is serial and off the caller's goroutine. A change
// arriving during compilation remains queued for the next compilation.
// Cancellation stops delivery and new compilations; the caller owns tree.
func Reload[T any](ctx context.Context, tree *Tree, compile func() (T, error)) <-chan Result[T] {
	results := make(chan Result[T], 1)
	go func() {
		defer close(results)
		compileOne := func() bool {
			if ctx.Err() != nil {
				return false
			}
			value, err := compile()
			select {
			case results <- Result[T]{Value: value, Err: err}:
				return true
			case <-ctx.Done():
				return false
			}
		}
		if !compileOne() {
			return
		}
		for {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-tree.Changes():
				if !ok || !compileOne() {
					return
				}
			}
		}
	}()
	return results
}
