package particule

import (
	"image"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/assets"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"

	"github.com/hajimehoshi/ebiten/v2"
)

// Draw permet d'afficher les particules dans une *ebiten.Image
// (en pratique, celle qui représente la fenêtre de jeu) en
// fonction des charactéristiques des particules (position, vitesse,
// durée) et de la position de la caméra (le personnage
// est affiché relativement à la caméra).
func (p Particule) Draw(screen *ebiten.Image, charX, charY int) {
	if configuration.Global.ParticulesEffect && configuration.Global.ParticuleSpeed != 0 && configuration.Global.ParticuleDuration != 0 {
		xShift := 0

		//utiliser la bonne image en fonction du sens des particules
		switch p.orientation {
		case orientedUp:
			xShift = 0
		case orientedDown:
			xShift = configuration.Global.TileSize
		case orientedRight:
			xShift = configuration.Global.TileSize * 2
		case orientedLeft:
			xShift = configuration.Global.TileSize * 3
		}
		// ajout d'un shift de la position pour l'esthétique
		yPosShift := -5

		xTileForDisplay := p.XSpawn - charX + configuration.Global.ScreenCenterTileX
		yTileForDisplay := p.YSpawn - charY + configuration.Global.ScreenCenterTileY
		xPos := (xTileForDisplay) * configuration.Global.TileSize
		yPos := (yTileForDisplay) * configuration.Global.TileSize

		op := &ebiten.DrawImageOptions{}
		// sens des particules
		switch p.orientation {
		case orientedDown:
			op.GeoM.Translate(float64(xPos), float64(yPos+yPosShift+p.shift))
		case orientedUp:
			op.GeoM.Translate(float64(xPos), float64(yPos+yPosShift-p.shift))
		case orientedLeft:
			op.GeoM.Translate(float64(xPos-p.shift), float64(yPos+yPosShift))
		case orientedRight:
			op.GeoM.Translate(float64(xPos+p.shift), float64(yPos+yPosShift))
		}

		if p.particuleAnimation {
			screen.DrawImage(assets.ParticuleImage.SubImage(
				image.Rect(xShift, 0, xShift+configuration.Global.TileSize, configuration.Global.TileSize),
			).(*ebiten.Image), op)
		}
	}
}
