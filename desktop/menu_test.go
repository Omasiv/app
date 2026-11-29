package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Every item's accelerator must parse; a bad one is only logged at run time and the item loses its
// shortcut without a sign.
func TestBuildMenuAccelerators(t *testing.T) {
	// Roles and accelerator errors need an application to exist.
	application.New(application.Options{Name: "omasiv-test"})
	_, items := buildMenu(func(string) {})
	for _, s := range appMenuSections {
		for _, g := range s.items {
			for _, it := range g {
				mi, ok := items[it.command]
				if !ok {
					t.Fatalf("%s: no menu item", it.command)
				}
				if it.accel != "" && mi.GetAccelerator() == "" {
					t.Errorf("%s: accelerator %q did not parse", it.command, it.accel)
				}
			}
		}
	}
	for _, it := range viewItems {
		if mi := items[it.command]; it.accel != "" && mi.GetAccelerator() == "" {
			t.Errorf("%s: accelerator %q did not parse", it.command, it.accel)
		}
	}
}
