package main

import (
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	defaultWindowWidth  = 500
	defaultWindowHeight = 760
	minWindowWidth      = 420
	minWindowHeight     = 620
)

// WindowState is where the window was last left, in content coordinates.
type WindowState struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
}

func loadWindowState(path string) (WindowState, bool) {
	if path == "" {
		return WindowState{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return WindowState{}, false
	}
	var state WindowState
	if err := json.Unmarshal(data, &state); err != nil {
		return WindowState{}, false
	}
	if state.Width <= 0 || state.Height <= 0 {
		return WindowState{}, false
	}
	return state, true
}

func saveWindowState(path string, state WindowState) error {
	if path == "" {
		return nil
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(data, '\n'))
}

func clampWindowSize(width, height int) (int, int) {
	return max(minWindowWidth, width), max(minWindowHeight, height)
}

func windowOnScreens(state WindowState, screens []*application.Screen) bool {
	for _, screen := range screens {
		area := screen.WorkArea
		if state.X < area.X+area.Width && state.X+state.Width > area.X &&
			state.Y < area.Y+area.Height && state.Y+state.Height > area.Y {
			return true
		}
	}
	return false
}

// windowTracker writes the window's place after it moves or resizes, so the
// next launch opens it where the user left it. Sizes are saved in content
// coordinates, leaving out the frame the window reports around its content.
type windowTracker struct {
	app                         *application.App
	win                         *application.WebviewWindow
	path                        string
	restored                    bool
	initialWidth, initialHeight int

	mu          sync.Mutex
	state       WindowState
	frameWidth  int
	frameHeight int
	frameKnown  bool
	timer       *time.Timer
}

func newWindowTracker(app *application.App, win *application.WebviewWindow, path string, saved WindowState, restored bool, initialWidth, initialHeight int) *windowTracker {
	return &windowTracker{
		app:           app,
		win:           win,
		path:          path,
		restored:      restored,
		initialWidth:  initialWidth,
		initialHeight: initialHeight,
		state:         saved,
	}
}

func (t *windowTracker) start() {
	if t.path == "" || t.win == nil {
		return
	}
	t.win.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) {
		t.learnFrame()
		t.ensureOnScreen()
	})
	t.win.OnWindowEvent(events.Common.WindowUnMaximise, func(*application.WindowEvent) {
		t.learnFrame()
		t.scheduleSave()
	})
	for _, eventType := range []events.WindowEventType{
		events.Common.WindowDidMove,
		events.Common.WindowDidResize,
		events.Common.WindowMaximise,
		events.Common.WindowRestore,
	} {
		t.win.OnWindowEvent(eventType, func(*application.WindowEvent) { t.scheduleSave() })
	}
	t.win.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) { t.saveNow() })
	// Fallback for a window whose show event never arrives.
	go func() {
		time.Sleep(600 * time.Millisecond)
		t.learnFrame()
	}()
}

// learnFrame notes how much bigger the native frame is than the content, once,
// while the window still has the content size it was asked for.
func (t *windowTracker) learnFrame() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.frameKnown || t.win == nil {
		return
	}
	if t.win.IsMaximised() || t.win.IsFullscreen() {
		return
	}
	width, height := t.win.Size()
	if width <= 0 || height <= 0 {
		return
	}
	t.frameWidth = max(0, width-t.initialWidth)
	t.frameHeight = max(0, height-t.initialHeight)
	t.frameKnown = true
}

// ensureOnScreen brings a window back to the primary display when the saved
// place is on a screen that is no longer connected.
func (t *windowTracker) ensureOnScreen() {
	if !t.restored || t.win == nil {
		return
	}
	if t.win.IsMaximised() || t.win.IsFullscreen() {
		return
	}
	t.mu.Lock()
	state := t.state
	t.mu.Unlock()
	screens := t.app.Screen.GetAll()
	if len(screens) == 0 || windowOnScreens(state, screens) {
		return
	}
	if primary := t.app.Screen.GetPrimary(); primary != nil {
		t.win.SetScreen(primary)
	} else {
		t.win.Center()
	}
}

func (t *windowTracker) scheduleSave() {
	t.mu.Lock()
	if t.timer != nil {
		t.timer.Stop()
	}
	t.timer = time.AfterFunc(300*time.Millisecond, t.saveNow)
	t.mu.Unlock()
}

func (t *windowTracker) saveNow() {
	if t.win == nil || t.path == "" {
		return
	}
	state := t.snapshot()
	if state.Width <= 0 || state.Height <= 0 {
		return
	}
	if err := saveWindowState(t.path, state); err != nil {
		log.Printf("save window state: %v", err)
	}
}

func (t *windowTracker) snapshot() WindowState {
	t.mu.Lock()
	state := t.state
	frameWidth, frameHeight, frameKnown := t.frameWidth, t.frameHeight, t.frameKnown
	t.mu.Unlock()

	if t.win.IsMaximised() {
		state.Maximised = true
		return state
	}
	state.Maximised = false
	if t.win.IsFullscreen() || t.win.IsMinimised() {
		return state
	}
	width, height := t.win.Size()
	x, y := t.win.Position()
	if frameKnown {
		width -= frameWidth
		height -= frameHeight
	}
	if width <= 0 || height <= 0 {
		return state
	}
	width, height = clampWindowSize(width, height)
	state.X, state.Y, state.Width, state.Height = x, y, width, height
	return state
}
