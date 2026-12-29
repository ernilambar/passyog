package main

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	idPassword      = "password"
	idNotice        = "notice"
	idStrengthLabel = "strength-label"
	idEntropy       = "entropy"
	idLength        = "length"
	idLengthValue   = "length-value"
	idCopy          = "copy"
	idRegenerate    = "regenerate"
	idLowercase     = "lowercase"
	idUppercase     = "uppercase"
	idDigits        = "digits"
	idSymbols       = "symbols"
	idSafeSymbols   = "safe-symbols"
	idNoLookalikes  = "no-lookalikes"
	idRequireEach   = "require-each"
)

// passwordView is the screen's state and the refs its controls bind to.
type passwordView struct {
	settings  *fluidui.Property[Settings]
	password  *fluidui.Property[string]
	entropy   *fluidui.Property[int]
	notice    *fluidui.Property[string]
	copyLabel *fluidui.Property[string]

	length             fluidui.Ref[float64]
	lengthText         fluidui.Ref[string]
	lowercase          fluidui.Ref[bool]
	uppercase          fluidui.Ref[bool]
	digits             fluidui.Ref[bool]
	symbols            fluidui.Ref[bool]
	safeSymbols        fluidui.Ref[bool]
	safeSymbolsEnabled fluidui.Ref[bool]
	noLookalikes       fluidui.Ref[bool]
	requireEach        fluidui.Ref[bool]

	level         fluidui.Ref[int]
	passwordText  fluidui.Ref[string]
	entropyText   fluidui.Ref[string]
	strengthLabel fluidui.Ref[string]
	hasPassword   fluidui.Ref[bool]
	hasNotice     fluidui.Ref[bool]

	ui        *fluidui.UI
	copyTimer *time.Timer
	copySeq   atomic.Uint64
}

func newPasswordView(settings *fluidui.Property[Settings]) *passwordView {
	password := fluidui.NewProperty("")
	password.MarkSecret()
	entropy := fluidui.NewProperty(-1)
	notice := fluidui.NewProperty("")
	copyLabel := fluidui.NewProperty("Copy")

	lengthField := fluidui.FieldOf(settings, func(s *Settings) *int { return &s.Length })
	symbolsField := fluidui.FieldOf(settings, func(s *Settings) *bool { return &s.Symbols })
	length := fluidui.Mapped(lengthField,
		func(n int) float64 { return float64(n) },
		func(value float64) int { return clampLength(int(math.Round(value))) })

	view := &passwordView{
		settings:  settings,
		password:  password,
		entropy:   entropy,
		notice:    notice,
		copyLabel: copyLabel,

		length:             length,
		lengthText:         fluidui.Computed(lengthField, strconv.Itoa),
		lowercase:          fluidui.FieldOf(settings, func(s *Settings) *bool { return &s.Lowercase }),
		uppercase:          fluidui.FieldOf(settings, func(s *Settings) *bool { return &s.Uppercase }),
		digits:             fluidui.FieldOf(settings, func(s *Settings) *bool { return &s.Digits }),
		symbols:            symbolsField,
		safeSymbols:        fluidui.FieldOf(settings, func(s *Settings) *bool { return &s.SafeSymbols }),
		safeSymbolsEnabled: fluidui.Computed(symbolsField, func(on bool) bool { return on }),
		noLookalikes:       fluidui.FieldOf(settings, func(s *Settings) *bool { return &s.NoLookalikes }),
		requireEach:        fluidui.FieldOf(settings, func(s *Settings) *bool { return &s.RequireEach }),
		level:              fluidui.Computed(entropy, strengthLevelFor),
		passwordText: fluidui.Computed(password, func(value string) string {
			if value == "" {
				return "—"
			}
			return value
		}),
		entropyText: fluidui.Computed(entropy, func(bits int) string {
			if bits < 0 {
				return "—"
			}
			return fmt.Sprintf("%d bits", bits)
		}),
		strengthLabel: fluidui.Computed(entropy, strengthLabelFor),
		hasPassword:   fluidui.Computed(password, func(value string) bool { return value != "" }),
		hasNotice:     fluidui.Computed(notice, func(value string) bool { return value != "" }),
	}
	return view
}

func strengthLevelFor(bits int) int {
	switch {
	case bits < 0:
		return 0
	case bits < 40:
		return 1
	case bits < 60:
		return 2
	case bits < 90:
		return 3
	default:
		return 4
	}
}

func strengthLabelFor(bits int) string {
	switch strengthLevelFor(bits) {
	case 1:
		return "Weak"
	case 2:
		return "Fair"
	case 3:
		return "Strong"
	case 4:
		return "Excellent"
	default:
		return "—"
	}
}

// generate makes a new password from the current settings. It runs on the
// goroutine that changed a setting, or the UI thread from a key or button.
func (v *passwordView) generate() {
	settings := v.settings.Get()
	if !settings.hasCharacterType() {
		v.password.Set("")
		v.entropy.Set(-1)
		v.notice.Set("Select at least one character type.")
		return
	}
	result, err := generatePassword(settings.passwordOptions())
	if err != nil {
		v.password.Set("")
		v.entropy.Set(-1)
		v.notice.Set(err.Error())
		return
	}
	v.notice.Set("")
	v.password.Set(result.Value)
	v.entropy.Set(int(math.Round(result.Entropy)))
}

func (v *passwordView) copyPassword() {
	value := v.password.Get()
	if value == "" {
		return
	}
	if v.ui == nil || v.ui.Clipboard == nil {
		v.notice.Set("Could not copy the password.")
		return
	}
	if err := v.ui.Clipboard.WriteText(value); err != nil {
		v.notice.Set("Could not copy the password.")
		return
	}
	v.notice.Set("")
	v.copyLabel.Set("Copied")
	if v.copyTimer != nil {
		v.copyTimer.Stop()
	}
	seq := v.copySeq.Add(1)
	v.copyTimer = time.AfterFunc(1600*time.Millisecond, func() {
		if v.copySeq.Load() == seq {
			v.copyLabel.Set("Copy")
		}
	})
}

// onKey keeps the window's shortcuts: Cmd+R and Space regenerate, Cmd+C copies.
func (v *passwordView) onKey(key fluidui.Key, mods fluidui.Modifiers) bool {
	if mods.Meta || mods.Control {
		switch key {
		case fluidui.KeyR:
			v.generate()
			return true
		case fluidui.KeyC:
			v.copyPassword()
			return true
		}
		return false
	}
	if key == fluidui.KeySpace && !mods.Alt && !mods.Shift {
		v.generate()
		return true
	}
	return false
}

func (v *passwordView) content() fluidui.Element {
	strengthMeter := fluidui.FlexRow(
		v.meterBar(1),
		v.meterBar(2),
		v.meterBar(3),
		v.meterBar(4),
	).Gap(3)

	display := fluidui.NewCard(fluidui.CardProps{},
		fluidui.Text("").ID(idPassword).BindText(v.passwordText).AccessibleName("Generated password").
			WithFontFamily(fluidui.MonospaceFont).FontSize(18).Weight(500),
		fluidui.Text("").ID(idNotice).BindText(v.notice).BindVisible(v.hasNotice).
			Tone(fluidui.ToneDestructive).FontSize(12),
		fluidui.NewSeparator(),
		fluidui.FlexRow(
			strengthMeter,
			fluidui.Text("").ID(idStrengthLabel).BindText(v.strengthLabel).FontSize(12).Weight(600),
			fluidui.Text("").ID(idEntropy).BindText(v.entropyText).FontSize(12).Muted().
				Grow(1).TextAlign(fluidui.TextAlignEnd),
		).Align(fluidui.AlignCenter).Gap(10),
	).ID("display").Padding(14, 18).Gap(10)

	actions := fluidui.FlexRow(
		fluidui.NewButton("Copy", fluidui.ButtonProps{
			Variant: fluidui.Outline,
			Icons:   fluidui.IconSlots{Leading: lucide.Copy},
		}).ID(idCopy).BindText(v.copyLabel).BindEnabled(v.hasPassword).
			OnClick(v.copyPassword).Grow(1).Basis(fluidui.Px(0)),
		fluidui.NewButton("Regenerate", fluidui.ButtonProps{
			Variant: fluidui.Default,
			Icons:   fluidui.IconSlots{Leading: lucide.RefreshCw},
		}).ID(idRegenerate).OnClick(v.generate).Grow(1).Basis(fluidui.Px(0)),
	).Gap(10)

	lengthCard := fluidui.NewCard(fluidui.CardProps{},
		fluidui.FlexRow(
			fluidui.Text("Length").Weight(500),
			fluidui.Slider().ID(idLength).Range(minLength, maxLength).Step(1).
				BindNumber(v.length).Grow(1).MinWidth(fluidui.Px(80)),
			fluidui.Text("").ID(idLengthValue).BindText(v.lengthText).Weight(600).Muted().
				Width(fluidui.Px(32)).TextAlign(fluidui.TextAlignEnd),
		).Align(fluidui.AlignCenter).Gap(12),
	).ID("length-card").Padding(12, 16)

	typesCard := fluidui.NewCard(fluidui.CardProps{Title: "Character types"},
		switchRow(idLowercase, "Lowercase", "a–z", v.lowercase, nil),
		switchRow(idUppercase, "Uppercase", "A–Z", v.uppercase, nil),
		switchRow(idDigits, "Digits", "0–9", v.digits, nil),
		switchRow(idSymbols, "Symbols", "! @ # $", v.symbols, nil),
	).ID("types-card")

	optionsCard := fluidui.NewCard(fluidui.CardProps{Title: "Options"},
		switchRow(idNoLookalikes, "Exclude look-alikes", "I l 1 O 0 o", v.noLookalikes, nil),
		switchRow(idRequireEach, "Require each type", "At least one of every selected type", v.requireEach, nil),
		switchRow(idSafeSymbols, "Safe symbols", "Shell-friendly: - _ . + = @", v.safeSymbols, v.safeSymbolsEnabled),
	).ID("options-card")

	footer := fluidui.Text("Made on this Mac with Go crypto/rand").
		ID("footer").FontSize(11).Muted().TextAlign(fluidui.TextAlignCenter).Fluid()

	appColumn := fluidui.FlexColumn(
		display,
		actions,
		lengthCard,
		typesCard,
		optionsCard,
		footer,
	).ID("app").Fluid().MaxWidth(fluidui.Px(520)).Padding(2, 22, 20, 22).Gap(12)

	scroll := fluidui.ScrollArea(
		fluidui.FlexColumn(appColumn).Align(fluidui.AlignCenter).Fluid(),
	).ID("scroll").Fluid().Grow(1)

	children := []fluidui.Element{}
	if runtime.GOOS == "darwin" {
		children = append(children, fluidui.FlexRow(
			fluidui.Text("Passyog").FontSize(13).Weight(600).Muted(),
		).ID("titlebar").Height(fluidui.Px(42)).Justify(fluidui.JustifyCenter).
			Align(fluidui.AlignCenter).WindowDrag().Fluid())
	}
	children = append(children, scroll)
	return fluidui.FlexColumn(children...).ID("root").Fill()
}

// switchRow builds a labelled switch. A non-nil enabled ref gates the row, so a
// dependent option dims with its control instead of looking clickable.
func switchRow(id, name, hint string, checked, enabled fluidui.Ref[bool]) fluidui.Element {
	label := fluidui.Text(name).ID(id + "-name").Weight(500)
	desc := fluidui.Text(hint).ID(id + "-hint").FontSize(11).Muted()
	toggle := fluidui.Switch().ID(id).BindChecked(checked).AccessibleName(name)
	if enabled != nil {
		label = label.BindEnabled(enabled)
		desc = desc.BindEnabled(enabled)
		toggle = toggle.BindEnabled(enabled)
	}
	return fluidui.FlexRow(
		fluidui.FlexColumn(label, desc).Gap(1).Grow(1),
		toggle,
	).Align(fluidui.AlignCenter).Gap(12)
}

func (v *passwordView) meterBar(segment int) fluidui.Element {
	return fluidui.NewProgress(0).
		ID(fmt.Sprintf("meter-%d", segment)).
		BindNumber(fluidui.Computed(v.level, func(level int) float64 {
			if level >= segment {
				return 1
			}
			return 0
		})).
		Width(fluidui.Px(18)).
		Height(fluidui.Px(4))
}
