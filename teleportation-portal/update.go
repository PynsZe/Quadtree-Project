package portal

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
)

func (p *Portals) Update(posCharX, posCharY int) {
	if configuration.Global.TeleportationPortal {
		if inpututil.IsKeyJustPressed(ebiten.KeyP) && !p.Active1 {
			p.X1 = posCharX
			p.Y1 = posCharY
			p.Active1 = true
		} else if inpututil.IsKeyJustPressed(ebiten.KeyP) && p.Active1 && !p.Active2 && !(posCharX == p.X1 && posCharY == p.Y1) {
			p.X2 = p.X1
			p.Y2 = p.Y1
			p.Active2 = true
			p.X1 = posCharX
			p.Y1 = posCharY
			p.Active1 = true
		} else if inpututil.IsKeyJustPressed(ebiten.KeyP) && p.Active1 && p.Active2 && !(posCharX == p.X1 && posCharY == p.Y1) {
			p.X2 = p.X1
			p.Y2 = p.Y1
			p.Active2 = true
			p.X1 = posCharX
			p.Y1 = posCharY
			p.Active1 = true

		}
	}
}
