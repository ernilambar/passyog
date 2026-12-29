package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSafeSymbolsFollowsSymbols(t *testing.T) {
	settings := fluidui.NewProperty(defaultSettings())
	view := newPasswordView(settings)

	if !view.safeSymbolsEnabled.Get() {
		t.Fatal("safe symbols disabled while symbols are on")
	}
	off := settings.Get()
	off.Symbols = false
	settings.Set(off)
	if view.safeSymbolsEnabled.Get() {
		t.Fatal("safe symbols enabled while symbols are off")
	}
	on := settings.Get()
	on.Symbols = true
	settings.Set(on)
	if !view.safeSymbolsEnabled.Get() {
		t.Fatal("safe symbols still disabled after symbols are back on")
	}
}

// The switch's checked state binds to safeSymbols and only its enabled state
// follows symbols, so the saved choice must survive a symbols round trip.
func TestSafeSymbolsSurvivesSymbolsToggle(t *testing.T) {
	settings := fluidui.NewProperty(defaultSettings())
	view := newPasswordView(settings)

	chosen := settings.Get()
	chosen.SafeSymbols = true
	settings.Set(chosen)

	off := settings.Get()
	off.Symbols = false
	settings.Set(off)

	on := settings.Get()
	on.Symbols = true
	settings.Set(on)

	if !settings.Get().SafeSymbols || !view.safeSymbols.Get() {
		t.Fatal("safe symbols choice lost while symbols were off")
	}
}
