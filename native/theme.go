package main

import "github.com/egoist/mygo/ui"

// tokens are the Oyama Tracker design system's semantic colors, light or
// dark, as tokens.json gives them (src/styles/oyama-tokens.css in the web
// app). The dark theme is only a swap of these values.
type tokens struct {
	bg, bgSubtle                                 ui.Color
	surface, surfaceMuted, surfaceHover, pressed ui.Color
	controlThumb, field                          ui.Color
	text, textMuted, textDisabled                ui.Color
	border, borderStrong                         ui.Color
	accent, accentHover, onAccent, accentInk     ui.Color
	accentSubtle                                 ui.Color
	focusRing                                    ui.Color
	warning, danger, positive                    ui.Color
	chartLine, chartGrid, chartAxis, chartBand   ui.Color
	chartDot                                     ui.Color
}

func ok(l, c, h float32) ui.Color { return ui.Oklch(l/100, c, h) }

var lightTokens = tokens{
	bg:           ok(100, 0, 0),
	bgSubtle:     ok(98.7, 0.002, 89),
	surface:      ok(100, 0, 0),
	surfaceMuted: ok(97.3, 0.004, 90),
	surfaceHover: ok(94.5, 0.004, 88),
	pressed:      ok(91, 0.007, 89),
	controlThumb: ok(100, 0, 0),
	field:        ok(100, 0, 0),
	text:         ok(20.5, 0.006, 90),
	textMuted:    ok(51.7, 0.013, 90),
	textDisabled: ok(72, 0.01, 88),
	border:       ok(91, 0.007, 89),
	borderStrong: ok(60, 0.012, 89),
	accent:       ok(55.5, 0.118, 38),
	accentHover:  ok(49, 0.105, 37),
	onAccent:     ok(100, 0, 0),
	accentInk:    ok(55.5, 0.118, 38),
	accentSubtle: ok(97.5, 0.012, 45),
	focusRing:    ok(55.5, 0.118, 38),
	warning:      ok(53, 0.13, 55),
	danger:       ok(53, 0.19, 27),
	positive:     ok(52, 0.11, 162),
	chartLine:    ok(65.8, 0.1131, 39.15),
	chartGrid:    ok(94.5, 0.004, 88),
	chartAxis:    ok(51.7, 0.013, 90),
	chartBand:    ui.RGBA(204, 120, 92, 0.1),
	chartDot:     ok(100, 0, 0),
}

var darkTokens = tokens{
	bg:           ok(20.5, 0.006, 90),
	bgSubtle:     ok(16.5, 0.005, 90),
	surface:      ok(25, 0.007, 88),
	surfaceMuted: ok(28.5, 0.008, 87),
	surfaceHover: ok(28.5, 0.008, 87),
	pressed:      ok(33, 0.009, 88),
	controlThumb: ok(33, 0.009, 88),
	field:        ok(25, 0.007, 88),
	text:         ok(98.7, 0.002, 89),
	textMuted:    ok(72, 0.01, 88),
	textDisabled: ok(51.7, 0.013, 90),
	border:       ok(33, 0.009, 88),
	borderStrong: ok(60, 0.012, 89),
	accent:       ok(72.5, 0.105, 39),
	accentHover:  ok(80.5, 0.085, 40),
	onAccent:     ok(16.5, 0.005, 90),
	accentInk:    ok(80.5, 0.085, 40),
	accentSubtle: ok(24.5, 0.04, 40),
	focusRing:    ok(80.5, 0.085, 40),
	warning:      ok(82, 0.13, 75),
	danger:       ok(74, 0.15, 22),
	positive:     ok(80, 0.13, 162),
	chartLine:    ok(72.5, 0.105, 39),
	chartGrid:    ok(28.5, 0.008, 87),
	chartAxis:    ok(72, 0.01, 88),
	chartBand:    ui.RGBA(223, 143, 116, 0.12),
	chartDot:     ok(20.5, 0.006, 90),
}

// Type styles from the design system's type scale.
const (
	fontDisplay = "SF Pro Display, system-ui"
	fontSans    = "" // the system's: SF Pro Text and PingFang on Apple

	sizeBody     = 15
	sizeLabel    = 13
	sizeFootnote = 12
	sizeMicro    = 11
	sizeTitleLG  = 26
	sizeReading  = 52 // reading-md: two readings side by side share it
)

// theme builds the MyGo theme from the tokens: radius-md (12px) for fields,
// the 4px grid, 15px body text and the one focus style, a 2px ring 2px out.
func theme(k tokens, dark bool) *ui.Theme {
	return &ui.Theme{
		Dark:            dark,
		Background:      k.bg,
		Surface:         k.surfaceMuted,
		SurfaceHover:    k.surfaceHover,
		SurfacePressed:  k.pressed,
		Border:          k.border,
		Text:            k.text,
		TextMuted:       k.textMuted,
		Accent:          k.accent,
		AccentHover:     k.accentHover,
		AccentPressed:   k.accentHover,
		AccentText:      k.onAccent,
		InactiveAccent:  k.accent,
		Danger:          k.danger,
		Warning:         k.warning,
		Success:         k.positive,
		Selection:       k.accent.Alpha(0.25),
		Focus:           k.focusRing,
		FocusRingWidth:  2,
		FocusRingOffset: 2,
		Scrollbar:       k.textMuted.Alpha(0.5),
		Radius:          12,
		Spacing:         4,
		FontSize:        sizeBody,
		Font:            fontSans,
	}
}
