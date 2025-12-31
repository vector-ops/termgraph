package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"time"

	gc "github.com/rthornton128/goncurses"
)

const (
	FOREGROUND = 0
	BACKGROUND = 1

	FPS = 60
)

type Vec2 struct {
	x float64
	y float64
}

type Vec2I struct {
	x int
	y int
}

type Vec3 struct {
	x float64
	y float64
	z float64
}

func main() {
	stdscr, err := gc.Init()
	if err != nil {
		log.Fatal(err)
	}
	defer gc.End()

	h, w := gc.StdScr().MaxYX()
	if h < 32 || w < 40 {
		gc.End() // restore terminal before printing errors
		fmt.Fprintf(os.Stderr, "Terminal too small. Minimum size: 32x40. Current size: %dx%d\n", h, w)
		return
	}

	if err := gc.StartColor(); err != nil {
		gc.End()
		fmt.Fprintf(os.Stderr, "Failed to start color mode: %v\n", err)
		return
	}

	gc.Echo(false)
	gc.CBreak(true)
	gc.Cursor(0)

	stdscr.Refresh()
	stdscr.Keypad(true)

	gc.UseDefaultColors()

	gc.InitPair(FOREGROUND, gc.C_GREEN, gc.C_BLACK)
	gc.InitPair(BACKGROUND, gc.C_BLACK, gc.C_BLACK)

	stdscr.Clear()
	ctx, cancel := context.WithCancel(context.Background())

	ch := make(chan gc.Key)

	go HandleKeyboardEvent(stdscr, cancel, ch)

	dz := 1.5

	var angle float64 = 0

	my, mx := stdscr.MaxYX()

	mv := Vec2{
		x: float64(mx) / 3,
		y: float64(my) / 3,
	}

	// size of the window
	// mv := Vec2{
	// 	x: 800.0,
	// 	y: 800.0,
	// }

	// win := createWindow(Vec2I{x: mx / 4, y: my / 5}, mv)

	// win.Clear()

	vs := []Vec3{
		{x: 0.5, y: 0.5, z: 0.5},
		{x: -0.5, y: 0.5, z: 0.5},
		{x: -0.5, y: -0.5, z: 0.5},
		{x: 0.5, y: -0.5, z: 0.5},
		{x: 0.5, y: 0.5, z: -0.5},
		{x: -0.5, y: 0.5, z: -0.5},
		{x: -0.5, y: -0.5, z: -0.5},
		{x: 0.5, y: -0.5, z: -0.5},
	}

	fs := [][]int{
		{0, 1, 2, 3},
		{4, 5, 6, 7},
		{0, 4},
		{1, 5},
		{2, 6},
		{3, 7},
	}

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		dt := 1.0 / FPS
		// dz += 1 * dt
		angle += math.Pi * dt
		clear(stdscr)
		// clear(win)

		// err := win.Box(gc.ACS_VLINE, gc.ACS_HLINE)
		// if err != nil {
		// 	panic(err)
		// }

		for _, v := range vs {
			point(stdscr, screen(mv, project(translateZ(rotateXZ(v, angle), dz))))
		}

		for _, f := range fs {
			for i := range f {
				v1 := vs[f[i]]
				v2 := vs[f[(i+1)%len(f)]]

				line(stdscr, screen(mv, project(translateZ(rotateXZ(v1, angle), dz))), screen(mv, project(translateZ(rotateXZ(v2, angle), dz))))
			}
		}

		gc.Update()
		time.Sleep(time.Second / FPS)
	}
}

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func line(win *gc.Window, p1, p2 Vec2I) {
	win.ColorOn(FOREGROUND)
	if p1.y == p2.y {
		y := p1.y
		x := min(p2.x, p1.x)
		w := int(Abs(p1.x - p2.x))
		win.HLine(y, x, '-', w)
		// for i := x; i < w; i++ {
		// 	win.MoveAddChar(y, i, '-')
		// }
	} else {

		x := p1.x
		y := min(p2.y, p1.y)
		h := int(Abs(p1.y - p2.y))

		win.VLine(y, x, '|', h)
		// for i := y; i < h; i++ {
		// 	win.MoveAddChar(i, x, '|')
		// }
	}
	win.ColorOff(FOREGROUND)
	win.NoutRefresh()
}

func clear(win *gc.Window) {
	win.Erase()
}

func rotateXZ(v Vec3, a float64) Vec3 {
	sin := math.Sin(a)
	cos := math.Cos(a)

	return Vec3{
		x: v.x*cos - v.z*sin,
		y: v.y,
		z: v.x*sin + v.z*cos,
	}
}

func translateZ(v Vec3, dz float64) Vec3 {
	return Vec3{x: v.x, y: v.y, z: v.z + dz}
}

func screen(mv Vec2, v Vec2) Vec2I {
	offX := mv.x / 2
	offY := mv.y / 2
	return Vec2I{
		x: int((v.x+1)/2*mv.x + offX),
		y: int((v.y+1)/2*mv.y + offY),
	}
}

func point(win *gc.Window, v Vec2I) error {
	win.ColorOn(FOREGROUND)
	win.MoveAddChar(v.y, v.x, '#')
	win.ColorOff(FOREGROUND)
	win.NoutRefresh()
	return nil
}

func project(v Vec3) Vec2 {
	return Vec2{
		x: v.x / v.z,
		y: v.y / v.z,
	}
}

func HandleKeyboardEvent(win *gc.Window, cancel context.CancelFunc, keyEventChan chan<- gc.Key) {
	for {
		ch := win.GetChar()
		switch ch {
		case 'q':
			cancel()
		default:
			keyEventChan <- ch
		}
	}
}

func createWindow(c Vec2I, s Vec2) *gc.Window {
	mwin, err := gc.NewWindow(int(s.y), int(s.x), c.y, c.x)
	if err != nil {
		panic(err)
	}

	return mwin
}
