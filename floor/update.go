package floor

import (
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
)

// Update se charge de stocker dans la structure interne (un tableau)
// de f une représentation de la partie visible du terrain à partir
// des coordonnées absolues de la case sur laquelle se situe la
// caméra.
//
// On aurait pu se passer de cette fonction et tout faire dans Draw.
// Mais cela permet de découpler le calcul de l'affichage.
func (f *Floor) Update(tileXPos, tileYPos int) {
	topLeftX := tileXPos - configuration.Global.ScreenCenterTileX
	topLeftY := tileYPos - configuration.Global.ScreenCenterTileY
	switch configuration.Global.FloorKind {
	case GridFloor:
		f.updateGridFloor(topLeftX, topLeftY)
	case FromFileFloor:
		f.updateFromFileFloor(topLeftX, topLeftY)
	case QuadTreeFloor:
		f.updateQuadtreeFloor(topLeftX, topLeftY)
	}

	//animation du sol
	if configuration.Global.FloorAnimation {
		f.tickCounter++
		if f.tickCounter > int(configuration.Global.FloorFrameAnimationChangingTime*60) {
			f.tickCounter = 0
			f.currentFloorFrame++
			if f.currentFloorFrame > configuration.Global.NumFloorFrameAnimation-1 {
				f.currentFloorFrame = 0
			}
		}
	}
}

// le sol est un quadrillage de tuiles d'herbe et de tuiles de désert
func (f *Floor) updateGridFloor(topLeftX, topLeftY int) {
	for y := 0; y < len(f.content); y++ {
		for x := 0; x < len(f.content[y]); x++ {
			absX := topLeftX
			if absX < 0 {
				absX = -absX
			}
			absY := topLeftY
			if absY < 0 {
				absY = -absY
			}
			f.content[y][x] = ((x + absX%2) + (y + absY%2)) % 2
		}
	}
}

// le sol est récupéré depuis un tableau, qui a été lu dans un fichier
//
// on recupère dans content une partie de fullContent en fonction de la taille de content
// si les coords sont en dehors, on donnne pour valuer -1

func (f *Floor) updateFromFileFloor(topLeftX, topLeftY int) {
	for y := 0; y < len(f.content); y++ {
		for x := 0; x < len(f.content[y]); x++ {
			tileX := topLeftX + x
			tileY := topLeftY + y
			// Sassurer que tileX et tileY sont dans les limites de fullContent
			if tileX >= 0 && tileY >= 0 && tileY < len(f.fullContent) && tileX < len(f.fullContent[tileY]) {
				f.content[y][x] = f.fullContent[tileY][tileX]
			} else {
				f.content[y][x] = -1
			}
		}
	}
}

// le sol est récupéré depuis un quadtree, qui a été lu dans un fichier
func (f *Floor) updateQuadtreeFloor(topLeftX, topLeftY int) {
	f.quadtreeContent.GetContent(topLeftX, topLeftY, f.content)
}
