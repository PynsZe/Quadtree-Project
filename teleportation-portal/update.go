package portal

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
)

func (p *PortalsCouple) Update(posCharX, posCharY int) {
	if configuration.Global.TeleportationPortal {
		if inpututil.IsKeyJustPressed(ebiten.KeyP) && !p.Portal1.Active {
			p.Portal1 = Portal{posCharX, posCharY, true}

		} else if inpututil.IsKeyJustPressed(ebiten.KeyP) && p.Portal1.Active && !(posCharX == p.Portal1.X && posCharY == p.Portal1.Y) {
			p.Portal2 = Portal{p.Portal1.X, p.Portal1.Y, true}
			p.Portal1 = Portal{posCharX, posCharY, true}

		}
		if configuration.Global.FloorAnimation {
			p.frameCounter++
			if p.frameCounter > int(configuration.Global.FloorFrameAnimationChangingTime*60) {
				p.frameCounter = 0
				p.currentFloorFrame++
				if p.currentFloorFrame > configuration.Global.NumFloorFrameAnimation-1 {
					p.currentFloorFrame = 0
				}
			}
		}
	}
}
