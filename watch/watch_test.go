package watch

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func awaitChange(t *testing.T, w *Tree) {
	t.Helper()
	select {
	case _, ok := <-w.Changes():
		if !ok {
			t.Fatal("watcher closed")
		}
	case err := <-w.Errors():
		t.Fatalf("watch error: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for change")
	}
}
func write(t *testing.T, path, value string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestRecursiveWatchAndAtomicSave(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.lua")
	write(t, entry, "old")
	nested := filepath.Join(dir, "modules")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatal(err)
	}
	module := filepath.Join(nested, "part.lua")
	write(t, module, "old")
	w, err := New(dir, 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	write(t, entry, "new")
	awaitChange(t, w)
	write(t, module, "new")
	awaitChange(t, w)

	// Editors often save to a temporary file and replace the target.
	tmp := filepath.Join(dir, ".main-tmp")
	write(t, tmp, "atomic")
	if err = os.Rename(tmp, entry); err != nil {
		t.Fatal(err)
	}
	awaitChange(t, w)
	write(t, entry, "after atomic save")
	awaitChange(t, w)

	// A whole directory may be created after preview starts.
	later := filepath.Join(dir, "created")
	if err = os.Mkdir(later, 0700); err != nil {
		t.Fatal(err)
	}
	awaitChange(t, w)
	script := filepath.Join(later, "component.lua")
	write(t, script, "new script")
	awaitChange(t, w)
	write(t, script, "new content")
	awaitChange(t, w)

	// File paths with generated binary output extensions do not trigger reload.
	write(t, filepath.Join(dir, "main.pdf"), "output")
	select {
	case <-w.Changes():
		t.Fatal("unexpected output-triggered reload")
	case <-time.After(350 * time.Millisecond):
	}
}

func TestClose(t *testing.T) {
	w, err := New(t.TempDir(), 0)
	if err != nil {
		t.Fatal(err)
	}
	w.Close()
	w.Close()
	if _, ok := <-w.Changes(); ok {
		t.Fatal("changes channel not closed")
	}
	if _, ok := <-w.Errors(); ok {
		t.Fatal("errors channel not closed")
	}
}
