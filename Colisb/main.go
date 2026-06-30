package colisb

import (
	"image/color"
	"math"
)

type Hitbox struct {
	x, y float64
	r    float64
	c    color.Color
}

func NewHitbox(x, y, r float64) *Hitbox {
	c := color.NRGBA{0, 0, 0, 255}
	return &Hitbox{x, y, r, c}
}

func (h *Hitbox) Move(x, y float64) {
	h.x += x
	h.y += y
}

func (h *Hitbox) IsColliding(b *Hitbox) bool {
	dx := b.x - h.x
	dy := b.y - h.y
	dist := math.Sqrt(dx*dx + dy*dy)
	return dist < h.r+b.r
}

func (h *Hitbox) Draw() (float64, float64, float64, color.Color) {
	return h.x, h.y, h.r, h.c
}
