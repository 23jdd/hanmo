package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

// Keep the editor API declarations in sync with the Go registrations.
func TestLuaAPIStub(t *testing.T) {
	const path = "../libs/hanmo.lua"
	runtime := New()
	defer runtime.Close()

	if err := runtime.state.DoString(`
		local live = require("hanmo")
		assert(dofile("../libs/hanmo.lua") == live)
		local names = {
			"document", "inline", "layout", "table", "paint", "page", "units"
		}
		for _, name in ipairs(names) do
			local group = dofile("../libs/hanmo/" .. name .. ".lua")
			for key, fn in pairs(group) do
				assert(live[key] == fn, key)
			end
		end
		for name, fn in pairs(live) do
			assert(_G[name] == fn, name)
		end
		__live_api = live
	`); err != nil {
		t.Fatal(err)
	}

	plain := lua.NewState()
	defer plain.Close()
	if err := plain.DoString(`package.path = "../libs/?.lua;" .. package.path`); err != nil {
		t.Fatal(err)
	}
	fn, err := plain.LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := plain.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}); err != nil {
		t.Fatal(err)
	}
	stub, ok := plain.Get(-1).(*lua.LTable)
	if !ok {
		t.Fatal("stub must return a module table")
	}
	live := runtime.state.GetGlobal("__live_api").(*lua.LTable)
	count := 0
	live.ForEach(func(key, value lua.LValue) {
		count++
		name := key.String()
		member := stub.RawGetString(name)
		if member.Type() != lua.LTFunction {
			t.Errorf("missing stub for %s", name)
		}
		if plain.GetGlobal(name) != member {
			t.Errorf("missing global declaration for %s", name)
		}
	})
	stub.ForEach(func(key, value lua.LValue) {
		if live.RawGetString(key.String()) == lua.LNil {
			t.Errorf("stub declares unregistered API %s", key)
		}
	})

	files, err := filepath.Glob("../libs/hanmo/*.lua")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 7 {
		t.Fatalf("expected 7 categorized API files, got %d", len(files))
	}
	files = append(files, path)
	examples := 0
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(source), "@param") {
			t.Errorf("%s: API docs must not use @param", file)
		}
		examples += strings.Count(string(source), "## Example")
	}
	// One Markdown example for each function, plus the module-level example.
	if examples != count+1 {
		t.Errorf("got %d API examples; want %d", examples, count+1)
	}
	if err := plain.DoString(`Text("not a runtime")`); err == nil || !strings.Contains(err.Error(), "editor stub") {
		t.Fatalf("stub execution must explain the missing runtime: %v", err)
	}
}
