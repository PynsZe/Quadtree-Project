package particule

// Init met en place un personnage. Pour le moment
// cela consiste simplement à initialiser une variable
// responsable de définir l'étape d'animation courante.
func (p *Particule) Init(charPosX, charPosY int) {
	p.XSpawn = charPosX
	p.YSpawn = charPosY

}
