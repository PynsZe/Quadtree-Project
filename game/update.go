package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
)

// Update met à jour les données du jeu à chaque 1/60 de seconde.
// Il faut bien faire attention à l'ordre des mises-à-jour car elles
// dépendent les unes des autres (par exemple, pour le moment, la
// mise-à-jour de la caméra dépend de celle du personnage et la définition
// du terrain dépend de celle de la caméra).
func (g *Game) Update() error {

	if inpututil.IsKeyJustPressed(ebiten.KeyD) {
		configuration.Global.DebugMode = !configuration.Global.DebugMode
	}
	g.character.Update(g.floor.Blocking(g.character.X, g.character.Y, g.camera.X, g.camera.Y), g.portal.Portal1.X, g.portal.Portal1.Y, g.portal.Portal2.X, g.portal.Portal2.Y, g.portal.Portal2.Active)
	g.camera.Update(g.character.X, g.character.Y)
	g.floor.Update(g.camera.X, g.camera.Y)
	g.portal.Update(g.character.X, g.character.Y)
	g.particule.Update(g.floor.Blocking(g.character.X, g.character.Y, g.camera.X, g.camera.Y), g.character.X, g.character.Y)

	return nil
}

func updateCamera(g *Game) {
	// Calcul des limites où la caméra peut se déplacer
	maxX := g.camera.MapSizeX - 1024 // 1024 est la largeur de la caméra (taille de l'écran)
	maxY := g.camera.MapSizeY - 1024 // 1024 est la hauteur de la caméra (taille de l'écran)

	// Si le personnage approche du bord gauche
	if g.character.X-g.camera.X <= 50 {
		// Empêcher la caméra de sortir de l'écran à gauche
		if g.camera.X > 0 {
			g.camera.X = g.character.X - 50
		}
	}

	// Si le personnage approche du bord droit
	if g.character.X-g.camera.X >= maxX-50 {
		// Empêcher la caméra de sortir de l'écran à droite
		if g.camera.X < maxX {
			g.camera.X = g.character.X - 1024
		}
	}

	// Si le personnage approche du bord du haut
	if g.character.Y-g.camera.Y <= 50 {
		// Empêcher la caméra de sortir de l'écran en haut
		if g.camera.Y > 0 {
			g.camera.Y = g.character.Y - 50
		}
	}

	// Si le personnage approche du bord du bas
	if g.character.Y-g.camera.Y >= maxY-50 {
		// Empêcher la caméra de sortir de l'écran en bas
		if g.camera.Y < maxY {
			g.camera.Y = g.character.Y - 1024
		}
	}
}
