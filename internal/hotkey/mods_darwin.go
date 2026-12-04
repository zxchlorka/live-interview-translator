package hotkey

import "golang.design/x/hotkey"

var mods = map[string]hotkey.Modifier{
	"OPTION": hotkey.ModOption, "ALT": hotkey.ModOption,
	"CTRL": hotkey.ModCtrl, "CONTROL": hotkey.ModCtrl,
	"SHIFT": hotkey.ModShift,
	"CMD":   hotkey.ModCmd, "COMMAND": hotkey.ModCmd,
}
