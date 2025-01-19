package particule

const (
	orientedDown int = iota
	orientedLeft
	orientedRight
	orientedUp
)

// Particule définit les charactéristiques d'une particule.
// Pour le moment seules les coordonnées absolues de l'endroit
// où elle se trouve sont exportées, mais vous pourrez
// ajouter des choses au besoins lors de votre développement.
//
// Les champs non exportés sont :
//   - XSpawn, YSpawn : les coordonnées absolues de l'endroit où la particule se trouve.
//   - orientation : l'orientation de la particule (haut, bas, gauche, droite). (inverse a celle du personnage)
//   - xInc, yInc : les incréments en X et Y à réaliser après la prochaine animation.
//   - shift : la position actuelle en pixels de la particule relativement à ses
//     coordonnées absolues.
//   - particuleAnimation : l'information de si l'animation de la particule est en cours ou pas.
//   - Speed : la vitesse de la particule en pixels par frame.
//   - AnimationTime : le nombre d'appels à update (ou de 1/60 de seconde) qui
//     ont eu lieu depuis la dernière étape d'animation.
type Particule struct {
	XSpawn, YSpawn     int
	orientation        int
	xInc, yInc         int
	shift              int
	particuleAnimation bool
	Speed              int // en pixel par frame
	AnimationTime      int //
}
