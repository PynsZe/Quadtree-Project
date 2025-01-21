package particule

import (
	"github.com/hajimehoshi/ebiten/v2"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
)

// Update met à jour la position des particules à chaque pas
// de temps, c'est-à-dire tous les 1/60 secondes.
func (p *Particule) Update(blocking [4]bool, charPosX, charPosY int) {

	if configuration.Global.ParticulesEffect && configuration.Global.ParticuleSpeed != 0 && configuration.Global.ParticuleDuration != 0 {
		if !p.particuleAnimation {
			// caractéristiques de particules à leurs apparitions
			if ebiten.IsKeyPressed(ebiten.KeyRight) {
				p.orientation = orientedLeft
				if !blocking[1] {
					p.xInc = -1
					p.particuleAnimation = true
					p.XSpawn = charPosX
					p.YSpawn = charPosY
				}
			} else if ebiten.IsKeyPressed(ebiten.KeyLeft) {
				p.orientation = orientedRight
				if !blocking[3] {
					p.xInc = 1
					p.particuleAnimation = true
					p.XSpawn = charPosX
					p.YSpawn = charPosY
				}
			} else if ebiten.IsKeyPressed(ebiten.KeyUp) {
				p.orientation = orientedDown
				if !blocking[0] {
					p.yInc = 1
					p.particuleAnimation = true
					p.XSpawn = charPosX
					p.YSpawn = charPosY
				}
			} else if ebiten.IsKeyPressed(ebiten.KeyDown) {
				p.orientation = orientedUp
				if !blocking[2] {
					p.yInc = -1
					p.particuleAnimation = true
					p.XSpawn = charPosX
					p.YSpawn = charPosY
				}
			}
		} else {
			// affichage + deplacement des particules
			p.AnimationTick++
			shiftStep := configuration.Global.ParticuleSpeed
			p.shift += shiftStep
			if p.AnimationTick >= int(configuration.Global.ParticuleDuration*configuration.Global.NumCharacterAnimImages*configuration.Global.NumFramePerCharacterAnimImage/2) {
				p.particuleAnimation = false
				p.AnimationTick = 0
				p.shift = 0

				p.XSpawn += p.xInc
				p.YSpawn += p.yInc
				p.xInc = 0
				p.yInc = 0

			}
		}
	}
}
