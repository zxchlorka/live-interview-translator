package hotkey

import "golang.design/x/hotkey"

var mods = map[string]hotkey.Modifier{
	"ALT": hotkey.ModAlt, "OPTION": hotkey.ModAlt,
	"CTRL": hotkey.ModCtrl, "CONTROL": hotkey.ModCtrl,
	"SHIFT": hotkey.ModShift,
	"WIN":   hotkey.ModWin,
}
