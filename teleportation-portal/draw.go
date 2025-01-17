package portal

import (
	"image"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/assets"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"

	"github.com/hajimehoshi/ebiten/v2"
)

// Draw permet d'afficher le personnage dans une *ebiten.Image
// (en pratique, celle qui représente la fenêtre de jeu) en
// fonction des charactéristiques du personnage (position, orientation,
// étape d'animation, etc) et de la position de la caméra (le personnage
// est affiché relativement à la caméra).
func (p *Portals) Draw(screen *ebiten.Image, portalX, portalY int) {

	//--------------------portal 1-----------------------------------
	if p.Active1 {
		//log.Println("Portal1 is ACTIVE")

		// Debug portal coordinates
		//log.Printf("Portal Position: X1 = %d, Y1 = %d", p.X1, p.Y1)

		xTileForDisplay1 := p.X1 - portalX + configuration.Global.ScreenCenterTileX
		yTileForDisplay1 := p.Y1 - portalY + configuration.Global.ScreenCenterTileY

		xPos1 := (xTileForDisplay1) * configuration.Global.TileSize
		yPos1 := (yTileForDisplay1) * configuration.Global.TileSize

		//log.Printf("Portal Position on screen: xPos = %d, yPos = %d", xPos1, yPos1)

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(xPos1), float64(yPos1))

		shiftX1 := 0
		shiftY1 := 0

		screen.DrawImage(
			assets.PortalImage.SubImage(
				image.Rect(shiftX1, shiftY1, shiftX1+configuration.Global.TileSize, shiftY1+configuration.Global.TileSize),
			).(*ebiten.Image), op,
		)
	}
	//--------------------portal 2-----------------------------------
	if p.Active2 {
		//log.Println("Portal2 is ACTIVE")

		// Debug portal coordinates
		//log.Printf("Portal Position: X1 = %d, Y1 = %d", p.X2, p.Y2)

		xTileForDisplay2 := p.X2 - portalX + configuration.Global.ScreenCenterTileX
		yTileForDisplay2 := p.Y2 - portalY + configuration.Global.ScreenCenterTileY

		xPos2 := (xTileForDisplay2) * configuration.Global.TileSize
		yPos2 := (yTileForDisplay2) * configuration.Global.TileSize

		//log.Printf("Portal Position on screen: xPos = %d, yPos = %d", xPos2, yPos2)

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(xPos2), float64(yPos2))

		shiftX2 := 0
		shiftY2 := 0

		screen.DrawImage(
			assets.PortalImage.SubImage(
				image.Rect(shiftX2, shiftY2, shiftX2+configuration.Global.TileSize, shiftY2+configuration.Global.TileSize),
			).(*ebiten.Image), op,
		)
	}
}
