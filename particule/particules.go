package particule

const (
	orientedDown int = iota
	orientedLeft
	orientedRight
	orientedUp
)

// Particule définit les charactéristiques d'une particule.
//
//   - XSpawn, YSpawn : les coordonnées absolues de l'endroit où la particule apparait.
//   - orientation : l'orientation de la particule (haut, bas, gauche, droite). (inverse a celle du personnage)
//   - xInc, yInc : les incréments en X et Y à réaliser après la prochaine animation.
//   - shift : la position actuelle en pixels de la particule relativement à ses
//     coordonnées absolues.
//   - particuleAnimation : l'information de si l'animation de la particule est en cours ou pas.
//   - Speed : la vitesse de la particule en pixels par frame.
//   - AnimationTick : nombre de frame qui se sont écoulées depuis l'apparition des particules

type Particule struct {
	XSpawn, YSpawn     int
	orientation        int
	xInc, yInc         int
	shift              int
	particuleAnimation bool
	Speed              int
	AnimationTick      int
}
