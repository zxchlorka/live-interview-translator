package hotkey

import "testing"

func TestParseSpec(t *testing.T) {
	mods, key, err := parse("Option+Space")
	if err != nil || len(mods) != 1 || key != keys["SPACE"] {
		t.Fatalf("Option+Space → %v %v %v", mods, key, err)
	}
	mods, key, err = parse("ctrl+shift+K")
	if err != nil || len(mods) != 2 || key != keys["K"] {
		t.Fatalf("ctrl+shift+K → %v %v %v", mods, key, err)
	}
	if _, _, err := parse("Option+Banana"); err == nil {
		t.Fatal("unknown key must fail")
	}
	if _, _, err := parse("Space"); err == nil {
		t.Fatal("hotkey without modifier must fail")
	}
}
