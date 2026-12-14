// Command native is the trial of the Oyama HRT Tracker as a native app in
// MyGo: the estradiol curve page, drawn by MyGo on the GPU with no web page,
// from the Go port of the PK model in ../pk.
//
//	go run .
package main

import (
	"fmt"
	"log"
	"math"

	"github.com/SmirnovaOyama/hrt-tracker-go/pk"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

var (
	routes      = []pk.Route{pk.Injection, pk.Oral, pk.Sublingual, pk.Gel}
	routeLabels = []string{"注射", "口服", "舌下", "凝胶"}
	esters      = []string{"EV", "EC", "EB", "EN", "EU", "E2"}
)

type app struct {
	route  int
	ester  string
	dose   float64
	every  float64 // days
	count  float64
	weight float64

	key          string
	xs, ys       []float32
	top          float64
	days         float64
	peak, trough float64
	err          string

	dark *bool // set by tests; nil follows the system
}

func newApp() *app {
	return &app{ester: "EV", dose: 5, every: 7, count: 6, weight: 60}
}

// compute reruns the model only when an input changed.
func (a *app) compute() {
	key := fmt.Sprint(a.route, a.ester, a.dose, a.every, a.count, a.weight)
	if key == a.key {
		return
	}
	a.key, a.err = key, ""
	ester := pk.Ester(a.ester)
	if routes[a.route] != pk.Injection {
		ester = pk.E2
	}
	n := int(a.count)
	events := make([]pk.DoseEvent, n)
	for i := range events {
		events[i] = pk.DoseEvent{Route: routes[a.route], Ester: ester, DoseMG: a.dose, TimeH: float64(i) * a.every * 24}
	}
	curve, err := pk.NewCurve(events, nil, a.weight)
	if err != nil {
		a.err = err.Error()
		return
	}
	spanH := (float64(n)*a.every + 14) * 24
	const samples = 1500
	a.xs, a.ys = make([]float32, samples), make([]float32, samples)
	values := make([]float64, samples)
	maxV := 0.0
	for i := range values {
		values[i] = curve.E2(spanH * float64(i) / (samples - 1))
		maxV = math.Max(maxV, values[i])
	}
	a.top = chart.NewLinear(0, maxV).Nice(4).Hi
	for i, v := range values {
		a.xs[i] = float32(i) / (samples - 1)
		a.ys[i] = float32(v / a.top)
	}
	a.days = spanH / 24
	last := float64(n-1) * a.every * 24
	a.peak, a.trough = 0, math.Inf(1)
	for t := last - a.every*24; t <= last; t += 0.25 {
		c := curve.E2(t)
		a.peak, a.trough = math.Max(a.peak, c), math.Min(a.trough, c)
	}
}

// tokens returns the design system's colors for the system's appearance,
// or for the one a test asks for.
func (a *app) tokens(c *ui.Context) (tokens, bool) {
	dark := c.Theme().Dark
	if a.dark != nil {
		dark = *a.dark
	}
	if dark {
		return darkTokens, true
	}
	return lightTokens, false
}

func (a *app) view(c *ui.Context) {
	a.compute()
	k, dark := a.tokens(c)
	c.SetTheme(theme(k, dark).WithPreferences(c.Preferences()))
	pill := *c.Theme()
	pill.Radius = 9999 // Segmented and every button are radius-full

	// The page: bg, content on the 4px grid, space-8 at the sides.
	ui.Column(c).Fill().Padding(32).Gap(24).Children(func() {
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, "雌二醇估算").Font(fontDisplay).FontSize(sizeTitleLG).FontWeight(600).LetterSpacing(-0.02 * sizeTitleLG)
			ui.Text(c, "估算跟着你填的剂量走").FontSize(sizeLabel).TextColor(k.textMuted)
		})

		ui.Row(c).Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Field(c, "途径", func() {
				ui.Themed(c, &pill).Background(ui.Transparent).Children(func() {
					ui.Segmented(c, &a.route, routeLabels...)
				})
			})
			if routes[a.route] == pk.Injection {
				// Selects: radius-md, the field fill and a border-strong edge.
				ui.Field(c, "药物", func() {
					ui.Select(c, &a.ester, esters).Width(96).Background(k.field).Border(1, k.borderStrong)
				})
			}
			ui.Field(c, "剂量 mg", func() { ui.NumberInput(c, &a.dose, 0.1, 200, 0.5).Width(116) })
			ui.Field(c, "间隔 天", func() { ui.NumberInput(c, &a.every, 0.25, 60, 0.5).Width(116) })
			ui.Field(c, "次数", func() { ui.NumberInput(c, &a.count, 1, 40, 1).Width(104) })
			ui.Field(c, "体重 kg", func() { ui.NumberInput(c, &a.weight, 30, 200, 1).Width(116) })
		})

		if a.err != "" {
			ui.Text(c, a.err).TextColor(k.danger)
			return
		}

		// The readings, the star of the page: large and light, with
		// tabular figures and the unit after them in text-muted.
		if a.count > 1 {
			ui.Row(c).Gap(48).Children(func() {
				reading := func(name string, v float64) {
					ui.Column(c).Gap(6).Children(func() {
						ui.Text(c, name).FontSize(sizeLabel).FontWeight(500).TextColor(k.textMuted)
						ui.Row(c).Gap(8).AlignItems(ui.Baseline).Children(func() {
							ui.Textf(c, "%.0f", v).Font(fontDisplay).FontSize(sizeReading).FontWeight(300).
								LetterSpacing(-0.035 * sizeReading).LineHeight(1).FontFeatures("tnum")
							ui.Text(c, "pg/mL").FontSize(sizeBody).TextColor(k.textMuted)
						})
					})
				}
				reading("最后一个间隔的峰值", a.peak)
				reading("谷值", a.trough)
			})
		}

		// The curve: chart-line over the chart-band target range, on a
		// chart-grid, with chart-axis numbers in the micro style.
		y := chart.NewLinear(0, a.top)
		x := chart.NewLinear(0, a.days)
		label := func(side chart.Side, tick chart.Tick) {
			ui.Text(c, tick.Label).NoWrap().FontSize(sizeMicro).FontWeight(500).FontFeatures("tnum").TextColor(k.chartAxis)
		}
		chart.Plot(c, chart.Axes{Left: y.Ticks(4), Bottom: x.Ticks(8), Label: label}, func(area ui.Element) {
			area.Label("雌二醇浓度估算曲线，单位 pg/mL").Draw(func(p *ui.Painter, r ui.Rect) {
				for _, tick := range y.Ticks(4) {
					p.Line(r.X, chart.Y(r, tick.At), r.X+r.W, chart.Y(r, tick.At), 1, k.chartGrid)
				}
				lo, hi := float32(min(targetLow/a.top, 1)), float32(min(targetHigh/a.top, 1))
				if lo < 1 {
					yHi, yLo := chart.Y(r, hi), chart.Y(r, lo)
					p.Fill(ui.Rect{X: r.X, Y: yHi, W: r.W, H: yLo - yHi}, k.chartBand, 0)
					dashed(p, r.X, r.X+r.W, yLo, k.chartAxis.Alpha(0.6))
					if hi < 1 {
						dashed(p, r.X, r.X+r.W, yHi, k.chartAxis.Alpha(0.6))
					}
				}
				p.StrokePath(chart.Line(r, a.xs, a.ys, chart.CurveLinear), 2, k.chartLine)
			})
		}).Grow(1).MinHeight(200).Gap(6)

		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, "浅色带是常用的参考范围 100 到 200 pg/mL").FontSize(sizeFootnote).TextColor(k.textMuted)
			ui.Text(c, "这些都是估算，以血检和医生的意见为准").FontSize(sizeFootnote).TextColor(k.textMuted)
		})
	})
}

// The usual target band for transfeminine E2, as the web app's chart draws.
const targetLow, targetHigh = 100, 200

// dashed draws a horizontal 2-on 4-off dashed hairline, as the web app
// edges its target band.
func dashed(p *ui.Painter, x0, x1, y float32, col ui.Color) {
	for x := x0; x < x1; x += 6 {
		p.Line(x, y, min(x+2, x1), y, 1, col)
	}
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Oyama HRT Tracker",
			Width:   960,
			Height:  680,
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
