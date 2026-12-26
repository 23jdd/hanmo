package watch_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/paint"
	"github.com/23jdd/Hanmo/watch"
)

// Exercise the same filesystem -> reload worker -> real Lua compilation ->
// display list pipeline used by the GUI, without requiring a window server.
func TestLiveDocumentReload(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.lua")
	module := filepath.Join(dir, "content.lua")
	write := func(path, source string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(entry, `return Document{require("content")()}`)
	write(module, `return function() return Paragraph{Text("initial")} end`)
	tree, err := watch.New(dir, 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	updates := watch.Reload(ctx, tree, func() (paint.DisplayList, error) {
		result, err := e.CompileFile(entry)
		if err != nil {
			return paint.DisplayList{}, err
		}
		return result.Display, nil
	})
	await := func() watch.Result[paint.DisplayList] {
		t.Helper()
		select {
		case r, ok := <-updates:
			if !ok {
				t.Fatal("reload worker closed")
			}
			return r
		case err := <-tree.Errors():
			t.Fatalf("watch error: %v", err)
		case <-time.After(10 * time.Second):
			t.Fatal("timed out waiting for compilation")
		}
		return watch.Result[paint.DisplayList]{}
	}
	initial := await()
	if initial.Err != nil || len(initial.Value.Pages) != 1 {
		t.Fatalf("initial compilation: %v", initial.Err)
	}
	// Change a required file, not just the entry. New Lua runtime must load it.
	write(module, `return function() return Paragraph{Text("updated module")} end`)
	changed := await()
	if changed.Err != nil || len(changed.Value.Pages) != 1 {
		t.Fatalf("module reload: %v", changed.Err)
	}
	if len(changed.Value.Pages[0].Commands) == 0 {
		t.Fatal("module reload has no drawing commands")
	}
	write(entry, `return Document{require("content")(),PageBreak{},Paragraph{Text("second")}}`)
	two := await()
	if two.Err != nil || len(two.Value.Pages) != 2 {
		t.Fatalf("expected two pages: %v", two.Err)
	}
	write(entry, `return Document{`)
	if r := await(); r.Err == nil {
		t.Fatal("syntax error not reported")
	}
	// Recompilation continues after an error.
	write(entry, `return Document{Paragraph{Text("recovered")},PageBreak{},Paragraph{Text("2")},PageBreak{},Paragraph{Text("3")}}`)
	recovered := await()
	if recovered.Err != nil || len(recovered.Value.Pages) != 3 {
		t.Fatalf("recovery: %v", recovered.Err)
	}
	cancel()
	select {
	case _, ok := <-updates:
		if ok {
			t.Fatal("unexpected compilation after cancellation")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reload worker did not stop")
	}
}
