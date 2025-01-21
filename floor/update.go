package floor

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
)

// Update se charge de stocker dans la structure interne (un tableau)
// de f une représentation de la partie visible du terrain à partir
// des coordonnées absolues de la case sur laquelle se situe la
// caméra.
//
// On aurait pu se passer de cette fonction et tout faire dans Draw.
// Mais cela permet de découpler le calcul de l'affichage.
func (f *Floor) Update(camXPos, camYPos int) {
	topLeftX := camXPos - configuration.Global.ScreenCenterTileX
	topLeftY := camYPos - configuration.Global.ScreenCenterTileY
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

	if configuration.Global.Zoom {
		if inpututil.IsKeyJustPressed(ebiten.KeyK) {
			f.zoom()
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyL) {
			f.dezoom()
		}
		f.updateQuadtreeFloor(topLeftX, topLeftY)
	}

}

func (f *Floor) zoom() {

	if configuration.Global.NumTileX > 2 && configuration.Global.NumTileY > 2 {

		configuration.Global.NumTileX -= 2
		configuration.Global.NumTileY -= 2

		// supprime la 1ere ligne et la derniere
		f.content = f.content[1 : len(f.content)-1]

		// retire la premiere et derniere valeur de chaque ligne
		for i := range f.content {
			f.content[i] = f.content[i][1 : len(f.content[i])-1]
		}

		configuration.SetComputedFields()
	}

}
func (f *Floor) dezoom() {
	configuration.Global.NumTileX += 2
	configuration.Global.NumTileY += 2

	// cree un nouveau tableau pour avoir les nouvelles dimensions de la carte
	newContent := make([][]int, configuration.Global.NumTileY)
	for i := range newContent {
		newContent[i] = make([]int, configuration.Global.NumTileX)
	}

	// copy la map actuelle dans le nouveau tableau et le deplaçant d'une ligne et d'une colonne
	for i := 0; i < len(f.content); i++ {
		newContent[i+1] = append([]int{0, 0}, f.content[i]...)
	}
	f.content = newContent
	configuration.SetComputedFields()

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
