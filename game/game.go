package game

import (
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/camera"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/character"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/floor"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/particule"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/teleportation-portal"
)

// Game est le type permettant de représenter les données du jeu.
// Aucun champs n'est exporté pour le moment.
//
// Les champs non exportés sont :
//   - camera : la représentation de la caméra
//   - floor : la représentation du terrain
//   - character : la représentation du personnage
//   - character : la représentation des portail
//   - character : la représentation des particules
type Game struct {
	camera    camera.Camera
	floor     floor.Floor
	character character.Character
	portal    portal.PortalsCouple
	particule particule.Particule
}
