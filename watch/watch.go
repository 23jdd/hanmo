// Package watch coalesces project file changes for live document preview.
package watch

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Tree watches a project directory, including subsequently created subdirectories.
// Channels are closed when Close returns.
type Tree struct {
	native   *fsnotify.Watcher
	root     string
	debounce time.Duration
	changes  chan struct{}
	errors   chan error
	stop     chan struct{}
	done     chan struct{}
	once     sync.Once
	dirs     map[string]struct{}
}

func New(dir string, debounce time.Duration) (*Tree, error) {
	if debounce <= 0 {
		debounce = 180 * time.Millisecond
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", root)
	}
	native, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	t := &Tree{native: native, root: root, debounce: debounce, changes: make(chan struct{}, 1), errors: make(chan error, 8), stop: make(chan struct{}), done: make(chan struct{}), dirs: make(map[string]struct{})}
	if err = t.addTree(root); err != nil {
		native.Close()
		return nil, err
	}
	go t.loop()
	return t, nil
}
func (t *Tree) Changes() <-chan struct{} { return t.changes }
func (t *Tree) Errors() <-chan error     { return t.errors }
func (t *Tree) Close()                   { t.once.Do(func() { close(t.stop) }); <-t.done }

func ignoredDir(name string) bool {
	switch strings.ToLower(name) {
	case ".git", ".idea", ".vscode", "node_modules":
		return true
	}
	return false
}
func relevant(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".lua", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".tif", ".tiff", ".ttf", ".otf", ".ttc", ".json", ".csv", ".tsv", ".txt", ".md", ".xml", ".yaml", ".yml", ".toml", ".svg":
		return true
	}
	return false
}
func (t *Tree) addTree(root string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if path != t.root && ignoredDir(d.Name()) {
			return filepath.SkipDir
		}
		path = filepath.Clean(path)
		if _, ok := t.dirs[path]; ok {
			return nil
		}
		if err := t.native.Add(path); err != nil {
			return fmt.Errorf("watch %s: %w", path, err)
		}
		t.dirs[path] = struct{}{}
		return nil
	})
}
func (t *Tree) removeTree(root string) {
	for dir := range t.dirs {
		rel, err := filepath.Rel(root, dir)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			_ = t.native.Remove(dir)
			delete(t.dirs, dir)
		}
	}
}
func (t *Tree) report(err error) {
	select {
	case t.errors <- err:
	default:
	}
}
func (t *Tree) loop() {
	defer close(t.done)
	defer close(t.changes)
	defer close(t.errors)
	defer t.native.Close()
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	var tick <-chan time.Time
	schedule := func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(t.debounce)
		tick = timer.C
	}
	for {
		select {
		case <-t.stop:
			return
		case <-tick:
			tick = nil
			select {
			case t.changes <- struct{}{}:
			default:
			}
		case err, ok := <-t.native.Errors:
			if !ok {
				return
			}
			t.report(err)
			// An overflow may have hidden a source change. Recompile once.
			schedule()
		case e, ok := <-t.native.Events:
			if !ok {
				return
			}
			if !e.Has(fsnotify.Create | fsnotify.Write | fsnotify.Remove | fsnotify.Rename) {
				continue
			}
			path := filepath.Clean(e.Name)
			_, wasDir := t.dirs[path]
			if wasDir && e.Has(fsnotify.Remove|fsnotify.Rename) {
				t.removeTree(path)
				schedule()
				if path == t.root {
					t.report(fmt.Errorf("watched project directory was removed or renamed: %s", path))
				}
				continue
			}
			if e.Has(fsnotify.Create) {
				if info, err := os.Stat(path); err == nil && info.IsDir() {
					if ignoredDir(filepath.Base(path)) {
						continue
					}
					if err := t.addTree(path); err != nil {
						t.report(err)
					}
					schedule()
					continue
				}
			}
			if relevant(path) {
				schedule()
			}
		}
	}
}
