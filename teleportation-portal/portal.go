package portal

// Character définit les caractéristiques du portail .
//
// - X,Y : les coords du portail
// - Active : dit si le portail est posé ou non

type Portal struct {
	X, Y   int
	Active bool
}

// - couple de portail portal1 et portal2
// - variables necéssaires pour les animation du couple de portail
type PortalsCouple struct {
	Portal1           Portal
	Portal2           Portal
	frameCounter      int
	currentFloorFrame int
}
