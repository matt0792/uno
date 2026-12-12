package main

import "math"

const damping = 0.55

type Vec2 struct {
	x, y float64
}

type Trans1 struct {
	Current float64
	Desired float64
	Rate    float64
	vel     float64
}

func (t *Trans1) Update() {
	d := t.Desired - t.Current
	t.vel = (t.vel + d*t.Rate) * damping
	t.Current += t.vel

	if math.Abs(t.Desired-t.Current) < 0.001 && math.Abs(t.vel) < 0.001 {
		t.Current, t.vel = t.Desired, 0
	}
}

type Trans2 struct {
	Current Vec2
	Desired Vec2
	Rate    float64
	vel     Vec2
}

func NewTrans2(x, y, rate float64) Trans2 {
	p := Vec2{x, y}
	return Trans2{Current: p, Desired: p, Rate: rate}
}

func (t *Trans2) SetDest(dest Vec2) {
	t.Desired = dest
}

func (t *Trans2) Update() {
	t.vel.x = (t.vel.x + (t.Desired.x-t.Current.x)*t.Rate) * damping
	t.vel.y = (t.vel.y + (t.Desired.y-t.Current.y)*t.Rate) * damping
	t.Current.x += t.vel.x
	t.Current.y += t.vel.y

	dist := math.Hypot(t.Desired.x-t.Current.x, t.Desired.y-t.Current.y)
	if dist < 0.1 && math.Hypot(t.vel.x, t.vel.y) < 0.1 {
		t.Current, t.vel = t.Desired, Vec2{}
	}
}
