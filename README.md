# Oyama HRT Tracker in Go

A Go rewrite of [Oyama HRT Tracker](https://github.com/SmirnovaOyama/Oyama-s-HRT-Tracker)
as a native app in MyGo. The website stays as it is.

- `pk/`: the estradiol PK model (injection, oral, sublingual, gel, patch) from `src/domain`, ported
  to Go. `go test ./pk/` checks it against output of the TypeScript engine
  (`pk/testdata/e2_reference.json`, 18 regimens, 1925 time points each); the
  two agree to about 1e-13 pg/mL.
- `cmd/hrtcurve/`: one server-rendered page that draws the curve for a
  repeating dose, plain HTML and SVG with no JavaScript.

```
go test ./...
go run ./cmd/hrtcurve -addr :8080
```

Not ported yet: pellet, CPA, testosterone, SHBG and the
other submodels, calibration, storage, encryption, accounts and sharing.

## Native app (MyGo)

`native/` is the same curve page as a native window in
[MyGo](https://pkg.go.dev/github.com/egoist/mygo) v0.11.1, drawn on the GPU
with no web page. It needs Go 1.27.3 or newer.

It wears the Oyama Tracker design system: the tokens of the web app's
`src/styles/oyama-tokens.css` in `native/theme.go` (white page, warm
neutrals, terracotta as the only accent, the curve in `chart-line` over the
`chart-band` target range, readings large and light with tabular figures),
and the dark theme is the same tokens swapped, following the system.

![The curve page, light](docs/native-light.png)

```
cd native
go run .                               # opens the window
go test .                              # runs the page without a window
SCREENSHOT=shot.png go test -run Screenshot .
SCREENSHOT=dark.png SCREENSHOT_DARK=1 go test -run Screenshot .
GOOS=darwin GOARCH=arm64 go build .    # pure Go, cross-builds to every desktop (~16 MB)
```
