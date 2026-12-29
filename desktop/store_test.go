package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPanelOnTopSetting(t *testing.T) {
	// os.UserConfigDir reads a different variable on each system.
	home := t.TempDir()
	for _, k := range []string{"HOME", "AppData", "XDG_CONFIG_HOME"} {
		t.Setenv(k, home)
	}

	s := openStore()
	if !s.settings().PanelOnTop {
		t.Error("a new install should keep a docked panel on top")
	}

	// Settings saved before this option existed keep the old behaviour.
	old := []byte(`{"notifications":false,"panel":"right"}`)
	if err := os.WriteFile(filepath.Join(s.dir, "config.json"), old, 0o600); err != nil {
		t.Fatal(err)
	}
	s = openStore()
	if c := s.settings(); !c.PanelOnTop || c.Panel != "right" || c.Notifications {
		t.Errorf("older settings read as %+v", c)
	}

	s.update(func(c *config) { c.PanelOnTop = false })
	if openStore().settings().PanelOnTop {
		t.Error("turning it off was not remembered")
	}
}
