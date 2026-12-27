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
		-- The Go runtime preloads hanmo. Editor-only constructor stubs
		-- are intentionally loaded in a separate, plain Lua state below.
		assert(require("hanmo") == live)
		for key, value in pairs(require("hanmo.enums")) do
			assert(live[key] == value, key)
		end
		for name, value in pairs(live) do
			assert(_G[name] == value, name)
		end
		__live_api = live
	`); err != nil {
		t.Fatal(err)
	}

	plain := lua.NewState()
	defer plain.Close()
	if err := plain.DoString(`
		package.path = "../libs/?.lua;" .. package.path
		local editor = require("hanmo")
		for _, name in ipairs({"document", "inline", "layout", "table", "paint", "page", "units", "enums"}) do
			local group = require("hanmo." .. name)
			for key, value in pairs(group) do
				assert(editor[key] == value, key)
				assert(_G[key] == value, key)
			end
		end
		__stub_api = editor
	`); err != nil {
		t.Fatal(err)
	}
	stub, ok := plain.GetGlobal("__stub_api").(*lua.LTable)
	if !ok {
		t.Fatal("stub must return a module table")
	}
	live := runtime.state.GetGlobal("__live_api").(*lua.LTable)
	count := 0
	live.ForEach(func(key, value lua.LValue) {
		count++
		name := key.String()
		member := stub.RawGetString(name)
		if member.Type() != value.Type() {
			t.Errorf("stub %s: got %s, want %s", name, member.Type(), value.Type())
		} else if enum, ok := value.(*lua.LTable); ok {
			compareEnum(t, name, enum, member.(*lua.LTable))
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
	if len(files) != 8 {
		t.Fatalf("expected 8 categorized API files, got %d", len(files))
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
	// One Markdown example for each function or enum table, plus the module-level example.
	if examples != count+1 {
		t.Errorf("got %d API examples; want %d", examples, count+1)
	}
	if err := plain.DoString(`Text("not a runtime")`); err == nil || !strings.Contains(err.Error(), "editor stub") {
		t.Fatalf("stub execution must explain the missing runtime: %v", err)
	}
}

func compareEnum(t *testing.T, name string, live, stub *lua.LTable) {
	t.Helper()
	live.ForEach(func(key, value lua.LValue) {
		member := stub.RawGet(key)
		if member.Type() != value.Type() || member.String() != value.String() {
			t.Errorf("enum %s.%s: got %v, want %v", name, key, member, value)
		}
	})
	stub.ForEach(func(key, value lua.LValue) {
		if live.RawGet(key) == lua.LNil {
			t.Errorf("stub declares unknown enum %s.%s", name, key)
		}
	})
}
