package plugin

import (
	"fmt"
	"path/filepath"

	"github.com/23jdd/Hanmo/document"
	lua "github.com/yuin/gopher-lua"
)

type Runtime struct {
	state *lua.LState
}

func New() *Runtime {
	r := &Runtime{state: lua.NewState()}
	r.registerDocumentAPI()
	return r
}
func (r *Runtime) Close() {
	r.state.Close()
}

// LoadString executes a Lua chunk and reads its returned Document.
func (r *Runtime) LoadString(source string) (*document.Document, error) {
	fn, err := r.state.LoadString(source)
	if err != nil {
		return nil, err
	}
	return r.loadDocument(fn)
}

// LoadFile executes a Lua file and reads its returned Document.
func (r *Runtime) LoadFile(path string) (*document.Document, error) {
	// Let require resolve modules relative to the document, in addition to
	// standard Lua module paths. Documents execute as trusted local scripts.
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if pkg, ok := r.state.GetGlobal("package").(*lua.LTable); ok {
		old := pkg.RawGetString("path")
		dir := filepath.ToSlash(filepath.Dir(abs))
		pkg.RawSetString("path", lua.LString(dir+"/?.lua;"+dir+"/?/init.lua;"+old.String()))
		defer pkg.RawSetString("path", old)
	}
	fn, err := r.state.LoadFile(path)
	if err != nil {
		return nil, err
	}
	return r.loadDocument(fn)
}

func (r *Runtime) loadDocument(fn *lua.LFunction) (*document.Document, error) {
	L := r.state
	top := L.GetTop()
	defer L.SetTop(top)
	if err := L.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}); err != nil {
		return nil, err
	}
	node, ok := asNode(L.Get(-1))
	if !ok {
		return nil, fmt.Errorf("Lua chunk must return a Document")
	}
	doc, ok := node.(*document.Document)
	if !ok {
		return nil, fmt.Errorf("Lua chunk returned %s, expected Document", node.Kind())
	}
	if err := document.Validate(doc); err != nil {
		return nil, err
	}
	return doc, nil
}
