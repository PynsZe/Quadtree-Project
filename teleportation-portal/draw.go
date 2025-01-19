package portal

import (
	"image"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/assets"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"

	"github.com/hajimehoshi/ebiten/v2"
)

// Draw permet d'afficher le portail dans une *ebiten.Image
// (en pratique, celle qui représente la fenêtre de jeu) en
// fonction de la position du portail et de la position de la caméra (le portail
// est affiché relativement à la caméra).
func (p *PortalsCouple) Draw(screen *ebiten.Image, portalX, portalY int) {

	//--------------------portal 1-----------------------------------
	if p.Portal1.Active {

		xTileForDisplay1 := p.Portal1.X - portalX + configuration.Global.ScreenCenterTileX
		yTileForDisplay1 := p.Portal1.Y - portalY + configuration.Global.ScreenCenterTileY

		xPos1 := (xTileForDisplay1) * configuration.Global.TileSize
		yPos1 := (yTileForDisplay1) * configuration.Global.TileSize

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(xPos1), float64(yPos1))

		shiftX1 := 0
		shiftY1 := p.currentFloorFrame * configuration.Global.TileSize

		screen.DrawImage(
			assets.PortalImage.SubImage(
				image.Rect(shiftX1, shiftY1, shiftX1+configuration.Global.TileSize, shiftY1+configuration.Global.TileSize),
			).(*ebiten.Image), op,
		)
	}
	//--------------------portal 2-----------------------------------
	if p.Portal2.Active {

		xTileForDisplay2 := p.Portal2.X - portalX + configuration.Global.ScreenCenterTileX
		yTileForDisplay2 := p.Portal2.Y - portalY + configuration.Global.ScreenCenterTileY

		xPos2 := (xTileForDisplay2) * configuration.Global.TileSize
		yPos2 := (yTileForDisplay2) * configuration.Global.TileSize

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(xPos2), float64(yPos2))

		shiftX2 := 0
		shiftY2 := p.currentFloorFrame * configuration.Global.TileSize

		screen.DrawImage(
			assets.PortalImage.SubImage(
				image.Rect(shiftX2, shiftY2, shiftX2+configuration.Global.TileSize, shiftY2+configuration.Global.TileSize),
			).(*ebiten.Image), op,
		)
	}
}
