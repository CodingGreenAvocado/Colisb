package colisb

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Hitbox struct {
	x, y float64
	r    float64
}

func NewHitbox(x, y, r float64) *Hitbox {
	return &Hitbox{x, y, r}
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

func (h *Hitbox) DebugDraw() (float64, float64, float64, color.Color) {
	return h.x, h.y, h.r, color.RGBA{255, 255, 255, 0}
}

type Sprite struct {
	f  []*ebiten.Image
	i  int
	op *ebiten.DrawImageOptions
}

func NewSprite(f string) *Sprite {
	l, _, _ := ebitenutil.NewImageFromFile(f)
	i := make([]*ebiten.Image, 1)
	i = append(i, l)
	op := &ebiten.DrawImageOptions{}
	return &Sprite{i, 0, op}
}

func (s *Sprite) Draw(f int) (*ebiten.Image, *ebiten.DrawImageOptions) {
	return s.f[s.i], s.op
}

func (s *Sprite) NewFrame(f string) {
	l, _, _ := ebitenutil.NewImageFromFile(f)
	i := make([]*ebiten.Image, len(s.f)+1)
	i = s.f
	i = append(i, l)
}

func (s *Sprite) NextFrame() {
	s.i += 1
}

func (s *Sprite) Move(x, y float64) {
	s.op.GeoM.Translate(x, y)
}
