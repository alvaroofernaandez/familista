package main

import (
	"math"

	h "github.com/alvaroofernaandez/familista/brand/tools/hand"
)

// screen is one wallpaper: where content may sit (safe), how loud the decoration
// is (calm multiplies the theme opacities) and the CSS background-position.
type screen struct {
	name     string
	concept  string
	position string
	calm     float64
	desk     rect
	mob      rect
	draw     func(d *doc)
}

func (s screen) safe(f format) rect {
	if f.name == "desktop" {
		return s.desk
	}
	return s.mob
}

func (d *doc) isDesk() bool { return d.f.name == "desktop" }

// sky sprinkles the faint far layer everywhere outside the safe zone.
func (d *doc) sky(count int, minD float64, extra ...rect) {
	avoid := append([]rect{d.s.safe(d.f).grow(24 * d.f.k)}, extra...)
	d.scatter([]string{"so", "sp", "dt", "sp", "so", "st"}, count, minD, avoid, d.s.name+"/"+d.f.name, .7, 1.05)
}

var screens = []screen{
	{
		name:     "acceso",
		concept:  "Noche de Reyes: la casa con la ventana encendida es la protagonista abajo a la derecha; desde las tres coronas de la colina, una estela punteada rodea el formulario con tres cartas que crecen al acercarse a casa; luna y una estrella equilibran las esquinas.",
		position: "center center",
		calm:     1,
		desk:     rect{620, 130, 680, 800},
		mob:      rect{60, 560, 960, 1360},
		draw:     drawAcceso,
	},
	{
		name:     "inicio",
		concept:  "Fiesta en casa: una corona grande arriba a la izquierda tira de una guirnalda de banderines que cruza el borde superior; una estela baja por la derecha hasta el regalo con su lazo; el resto es papel limpio.",
		position: "center top",
		calm:     .9,
		desk:     rect{140, 200, 1640, 800},
		mob:      rect{48, 440, 984, 1720},
		draw:     drawInicio,
	},
	{
		name:     "carta",
		concept:  "Escribir la carta: hoja con renglones tenues y doble margen en lacre; el lápiz protagonista en el margen izquierdo deja un trazo de tinta roja hacia la corona; sello de lacre arriba a la derecha y un sobre listo abajo.",
		position: "left top",
		calm:     .85,
		desk:     rect{320, 110, 1280, 890},
		mob:      rect{108, 360, 924, 1800},
		draw:     drawCarta,
	},
	{
		name:     "invitacion",
		concept:  "Llega una carta: la puerta entreabierta con luz cálida es la protagonista; un sobre baja con su estela punteada desde la estrella hasta el felpudo, con maceta y regalo en el umbral.",
		position: "center bottom",
		calm:     1,
		desk:     rect{600, 120, 720, 800},
		mob:      rect{60, 480, 960, 1100},
		draw:     drawInvitacion,
	},
	{
		name:     "ajustes",
		concept:  "Casi nada: una corona en la esquina inferior derecha al final de una estela corta, con una estrella; un destello arriba a la izquierda equilibra la diagonal.",
		position: "right bottom",
		calm:     .7,
		desk:     rect{100, 90, 1640, 860},
		mob:      rect{48, 200, 984, 1900},
		draw:     drawAjustes,
	},
	{
		name:     "vacio",
		concept:  "Aterrizaje tranquilo: el avión de papel protagonista se posa abajo a la derecha tras una estela punteada con un bucle que viene del cielo; horizonte con hierba y una estrella grande arriba.",
		position: "center bottom",
		calm:     .9,
		desk:     rect{560, 140, 800, 720},
		mob:      rect{60, 440, 960, 1500},
		draw:     drawVacio,
	},
}

// loop is a trail from (x0,y0) to (x1,y1) with one small loop in the middle.
// The loop is one clean circle of radius r sitting on the trail at its midpoint.
func loop(x0, y0, x1, y1, r float64) []h.Pt {
	mx, my := (x0+x1)/2, (y0+y1)/2
	ang := math.Atan2(y1-y0, x1-x0)
	ux, uy := math.Cos(ang), math.Sin(ang)
	nx, ny := uy, -ux // left of travel when going up-right
	out := []h.Pt{P(x0, y0), P(x0+(mx-x0)*.5+nx*r*.3, y0+(my-y0)*.5+ny*r*.3)}
	cx, cy := mx+nx*r, my+ny*r
	start := math.Atan2(my-cy, mx-cx)
	for i := 0; i <= 8; i++ {
		a := start - 2*math.Pi*float64(i)/8
		out = append(out, P(cx+r*math.Cos(a)+ux*r*1.3*float64(i)/8, cy+r*math.Sin(a)+uy*r*1.3*float64(i)/8))
	}
	return append(out, P(mx+(x1-mx)*.5+ux*r*1.6, my+(y1-my)*.5+uy*r*1.6), P(x1, y1))
}

// swag is one hanging span of a garland from a to b, pinned at y top.
func swag(a, b, top, sag float64) []h.Pt {
	var p []h.Pt
	for i := 0; i <= 8; i++ {
		t := float64(i) / 8
		p = append(p, P(a+(b-a)*t, top+sag*4*t*(1-t)))
	}
	return p
}

// ribbon is a loose wavy ribbon end running from (x0, y0) to (x1, y1).
func (d *doc) ribbon(x0, y0, x1, y1, amp float64) {
	var p []h.Pt
	for i := 0; i <= 12; i++ {
		t := float64(i) / 12
		p = append(p, P(x0+(x1-x0)*t, y0+(y1-y0)*t+amp*d.f.k*math.Sin(t*3*math.Pi)*(1-t*.4)))
	}
	d.strokeW(h.Catmull(p, false, 1), 3*d.f.k, ` stroke="`+accent(d.t)+`"`)
}

// doorstep draws a floor line, an ajar door with warm light, a mat and a plant;
// (x, y) is the foot of the door, s its scale (door about 400 px tall at 1).
func (d *doc) doorstep(x, y, s float64) {
	k := d.f.k
	X := func(v float64) float64 { return x + v*s }
	Y := func(v float64) float64 { return y + v*s }
	// Warm light spilling on the floor; brighter at night so it reads as lamplight, not as a muddy block.
	if !d.t.hc {
		glow, lo, hi := d.t.gold, ".22", ".28"
		if d.t.name == "dark" {
			glow, lo, hi = "#B08212", "", "1" // corona.600, opaque: alpha gold over Noche turns olive
		}
		if lo != "" { // no floor spill at night: it reads as a brown stain
			d.base.WriteString(path(shape(pts(X(-40), Y(0), X(40), Y(0), X(160), Y(60), X(-120), Y(60)), "light", 1, 30), fill(d.t.gold)+` opacity="`+lo+`"`))
		}
		d.base.WriteString(path(shape(pts(X(-90), Y(-380), X(90), Y(-380), X(90), Y(0), X(-90), Y(0)), "glow", 1, 40), fill(glow)+` opacity="`+hi+`"`))
	}
	sws := ` stroke-width="` + n(sw*s) + `"`
	// Floor.
	d.strokeW(line(pts(X(-420), Y(4), d.f.W+20, Y(0)), "floor", 1.2*s, 40*s), sw*s, "")
	// Frame.
	d.strokeW(line(pts(X(-104), Y(2), X(-104), Y(-400), X(104), Y(-400), X(104), Y(2)), "frame", 1.2*s, 30*s), sw*s, "")
	// Open door leaf, hinged on the left, swung towards us.
	d.near.WriteString(path(shape(pts(X(-96), Y(-392), X(-24), Y(-360), X(-24), Y(40), X(-96), Y(0)), "leaf", 1.2*s, 30*s), fill(d.t.body)+sws))
	d.near.WriteString(path(h.Blob(X(-36), Y(-170), 5*s, 6, .8, h.SeedOf("wp/knob"), 1), fill(d.t.gold)+sws))
	// Star over the door.
	d.put(true, "st", X(0), Y(-430), 1.2*s/k, 0)
	// Mat with fringe.
	mat := shape(pts(X(-70), Y(30), X(70), Y(30), X(84), Y(62), X(-84), Y(62)), "mat", 1*s, 20*s)
	d.near.WriteString(path(mat, fill(d.t.red)+sws))
	fr := ""
	for i := 0; i < 7; i++ {
		fx := -72 + float64(i)*24
		fr += line(pts(X(fx), Y(64), X(fx+1), Y(76)), "fr"+string(rune('a'+i)), .4*s, 6*s)
	}
	d.near.WriteString(path(fr, ` stroke-width="`+n(2.4*s)+`"`))
	// Plant and a little gift waiting by the door.
	d.put(true, "pt", X(190), Y(-30), 1.6*s/k, 0)
	d.put(true, "gf", X(-190), Y(-26), 1*s/k, -6)
	// The door is the hero of the scene: register it for the composition tests.
	d.placed = append(d.placed, placement{"door", x, y - 200*s, 200 * s, true})
}
