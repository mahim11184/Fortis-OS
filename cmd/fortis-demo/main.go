package main

import (
	"fmt"
	"image/color"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	width = 1280
	height = 800
)

type window struct {
	name string
	x, y float32
	open bool
}

type desktop struct {
	windows []window
	dragging int
	offsetX, offsetY float32
}

var (
	background = color.RGBA{R: 12, G: 23, B: 41, A: 255}
	surface = color.RGBA{R: 25, G: 42, B: 64, A: 255}
	surface2 = color.RGBA{R: 34, G: 55, B: 82, A: 255}
	accent = color.RGBA{R: 72, G: 164, B: 255, A: 255}
	foreground = color.RGBA{R: 238, G: 246, B: 255, A: 255}
	subtle = color.RGBA{R: 157, G: 180, B: 207, A: 255}
)

func box(dst *ebiten.Image, x, y, w, h float32, c color.Color) {
	vector.DrawFilledRect(dst, x, y, w, h, c, false)
}

func hit(x, y, rx, ry, rw, rh float32) bool {
	return x >= rx && y >= ry && x <= rx+rw && y <= ry+rh
}

func (d *desktop) launch(name string) {
	for i := range d.windows {
		if d.windows[i].name == name {
			d.windows[i].open = true
			return
		}
	}
	n := len(d.windows)
	d.windows = append(d.windows, window{name: name, x: 310 + float32(n%4)*34, y: 155 + float32(n%4)*30, open: true})
}

func (d *desktop) Update() error {
	mx, my := ebiten.CursorPosition()
	x, y := float32(mx), float32(my)

	if ebiten.IsKeyPressed(ebiten.KeyEscape) {
		for i := range d.windows { d.windows[i].open = false }
	}
	if ebiten.IsKeyPressed(ebiten.KeyF1) { d.launch("About Fortis") }

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		if hit(x, y, 0, height-90, width, 90) {
			apps := []string{"Files", "Browser", "Settings", "Terminal"}
			start := float32(width)/2 - 210
			for i, app := range apps {
				if hit(x, y, start+float32(i)*104, height-76, 88, 58) { d.launch(app) }
			}
		} else if d.dragging < 0 {
			for i := len(d.windows)-1; i >= 0; i-- {
				w := &d.windows[i]
				if !w.open { continue }
				if hit(x, y, w.x+566, w.y+8, 26, 26) {
					w.open = false
					break
				}
				if hit(x, y, w.x, w.y, 600, 44) {
					d.dragging = i
					d.offsetX, d.offsetY = x-w.x, y-w.y
					break
				}
			}
		}
	}
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) { d.dragging = -1 }
	if d.dragging >= 0 && d.dragging < len(d.windows) {
		d.windows[d.dragging].x = x-d.offsetX
		d.windows[d.dragging].y = y-d.offsetY
	}
	return nil
}

func (d *desktop) Draw(screen *ebiten.Image) {
	screen.Fill(background)
	vector.DrawFilledCircle(screen, 1060, 260, 300, color.RGBA{R: 20, G: 68, B: 119, A: 100}, false)
	vector.DrawFilledCircle(screen, 1120, 300, 190, color.RGBA{R: 34, G: 105, B: 160, A: 90}, false)

	box(screen, 0, 0, width, 54, color.RGBA{R: 8, G: 17, B: 31, A: 245})
	ebitenutil.DebugPrintAt(screen, "FORTIS", 24, 21)
	ebitenutil.DebugPrintAt(screen, "Desktop", 112, 21)
	ebitenutil.DebugPrintAt(screen, time.Now().Format("Mon 02 Jan  15:04"), width-190, 21)

	widget(screen, 30, 88, 236, 112, "SYSTEM", "Fortis desktop demo", "Native Go prototype")
	widget(screen, 30, 214, 236, 112, "RESOURCES", "CPU   --%", "Memory   -- GB")
	widget(screen, 30, 340, 236, 112, "STORAGE", "Root volume", "Not connected")

	for _, w := range d.windows {
		if !w.open { continue }
		box(screen, w.x+7, w.y+9, 600, 390, color.RGBA{R: 0, G: 0, B: 0, A: 95})
		box(screen, w.x, w.y, 600, 390, surface)
		box(screen, w.x, w.y, 600, 44, surface2)
		box(screen, w.x, w.y, 600, 3, accent)
		ebitenutil.DebugPrintAt(screen, w.name, int(w.x+18), int(w.y+18))
		vector.DrawFilledCircle(screen, w.x+580, w.y+22, 9, color.RGBA{R: 221, G: 91, B: 104, A: 255}, false)
		switch w.name {
		case "Files":
			ebitenutil.DebugPrintAt(screen, "FORTIS FILES", int(w.x+24), int(w.y+78))
			for i, name := range []string{"Home", "Documents", "Downloads", "System"} {
				box(screen, w.x+20, w.y+108+float32(i)*54, 560, 42, surface2)
				ebitenutil.DebugPrintAt(screen, fmt.Sprintf(">  %s", name), int(w.x+38), int(w.y+124+float32(i)*54))
			}
		case "Browser":
			ebitenutil.DebugPrintAt(screen, "Browser application surface", int(w.x+24), int(w.y+86))
			ebitenutil.DebugPrintAt(screen, "A future native app will use Fortis application APIs.", int(w.x+24), int(w.y+118))
		case "Settings":
			ebitenutil.DebugPrintAt(screen, "FORTIS SETTINGS", int(w.x+24), int(w.y+82))
			ebitenutil.DebugPrintAt(screen, "Display     Appearance     Devices     About", int(w.x+24), int(w.y+122))
		case "Terminal":
			ebitenutil.DebugPrintAt(screen, "fortis@desktop:~ $", int(w.x+24), int(w.y+82))
			ebitenutil.DebugPrintAt(screen, "The Fortis command environment is planned.", int(w.x+24), int(w.y+112))
		default:
			ebitenutil.DebugPrintAt(screen, "Fortis OS — first native desktop UI prototype", int(w.x+24), int(w.y+82))
			ebitenutil.DebugPrintAt(screen, "Kernel direction: FreeBSD", int(w.x+24), int(w.y+118))
			ebitenutil.DebugPrintAt(screen, "Primary userland: Go  |  Targets: AMD64 + ARM64", int(w.x+24), int(w.y+148))
			ebitenutil.DebugPrintAt(screen, "This is a UI demo, not a bootable OS image.", int(w.x+24), int(w.y+178))
		}
	}

	dockX := float32(width)/2 - 222
	box(screen, dockX, height-82, 444, 66, color.RGBA{R: 28, G: 47, B: 72, A: 245})
	for i, name := range []string{"Files", "Browser", "Settings", "Terminal"} {
		x := dockX+12+float32(i)*104
		box(screen, x, height-72, 88, 42, color.RGBA{R: 45, G: 73, B: 108, A: 255})
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%d", i+1), int(x+39), height-60)
		ebitenutil.DebugPrintAt(screen, name, int(x+13), height-23)
	}
	ebitenutil.DebugPrintAt(screen, "Fortis OS UI prototype  |  Click dock · Drag window title · F1 About · Esc close", 24, height-18)
}

func widget(dst *ebiten.Image, x, y, w, h float32, title, line1, line2 string) {
	box(dst, x, y, w, h, surface)
	box(dst, x, y, 3, h, accent)
	ebitenutil.DebugPrintAt(dst, title, int(x+16), int(y+18))
	ebitenutil.DebugPrintAt(dst, line1, int(x+16), int(y+52))
	ebitenutil.DebugPrintAt(dst, line2, int(x+16), int(y+78))
}

func (d *desktop) Layout(_, _ int) (int, int) { return width, height }

func main() {
	ebiten.SetWindowSize(width, height)
	ebiten.SetWindowTitle("Fortis OS — First Desktop Demo")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	d := &desktop{dragging: -1}
	if err := ebiten.RunGame(d); err != nil { log.Fatal(err) }
	_ = foreground
	_ = subtle
}
