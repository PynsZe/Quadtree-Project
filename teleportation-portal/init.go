package portal

//initialise les coordonnées du portail1
//sur le personnage

func (p *PortalsCouple) Init(charX, charY int) {
	p.Portal1 = Portal{p.Portal1.X, p.Portal1.Y, false}
}
