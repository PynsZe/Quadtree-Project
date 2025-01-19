package particule

// mise en place des coordonnées des particules
// à celles du joueur
func (p *Particule) Init(charPosX, charPosY int) {
	p.XSpawn = charPosX
	p.YSpawn = charPosY

}
