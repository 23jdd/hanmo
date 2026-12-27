// Package libs embeds parts of the public Lua API shared with the editor.
package libs

import _ "embed"

//go:embed hanmo/enums.lua
var enumSource string

// EnumSource returns the Lua constants shared by the runtime and editor.
func EnumSource() string { return enumSource }
