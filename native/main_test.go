package main

import (
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The page runs without a window: switch the route and check that the
// numbers the page shows follow the model.
func TestCurvePage(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 960, 640)
	if !tt.HasText("435") || !tt.HasText("106") {
		t.Fatalf("EV 5 mg every 7 days at 60 kg: texts %q", tt.Texts())
	}
	if err := tt.Click("口服"); err != nil {
		t.Fatal(err)
	}
	if a.route != 1 || tt.HasText("435") {
		t.Fatalf("after choosing oral: route %d, texts %q", a.route, tt.Texts())
	}
}

// With SCREENSHOT=path set, writes what the window shows to a PNG, in the
// dark theme with SCREENSHOT_DARK=1.
func TestScreenshot(t *testing.T) {
	path := os.Getenv("SCREENSHOT")
	if path == "" {
		t.Skip("SCREENSHOT not set")
	}
	a := newApp()
	dark := os.Getenv("SCREENSHOT_DARK") != ""
	a.dark = &dark
	img := ui.Render(a.view, 960, 680, 2)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
