package quadtree

// MakeFromArray construit un quadtree représentant un terrain
// étant donné un tableau représentant ce terrain.
func MakeFromArray(floorContent [][]int) (q Quadtree) {

	// on definit le taille du quadtree
	q.height = len(floorContent)
	q.width = len(floorContent[0])
	// si len(floorContent) vaut zéro, floorcontent[0] n'existe pas : le programme crash. Il ne faut pas s'inquéter

	// Création d'un noeud racine
	q.root = makeNode(0, 0, q.width, q.height, floorContent)

	return q
}

// crée un noeud puis récursivement ses enfants.
// - topLeftX, topLeftY : coordonnées du coin supérieur gauche du noeud.
// - width, height : largeur et hauteur du noeud.
// - t : tableau 2D d'entiers représentant le type de sol.
// Retourne :
// - *node : un pointeur vers le noeud créé.
func makeNode(topLeftX, topLeftY, width, height int, t [][]int) *node {

	//Définition des caracteristiques de base du noeud
	var n node
	n.topLeftX = topLeftX
	n.topLeftY = topLeftY
	n.width = width
	n.height = height

	if height == 0 || width == 0 {
		n.content = -1
		n.isLeaf = true
		return &n
	}
	//si le noeud n'est plus divisible par 2 on retourne le noeud avec le contenu du tableau au mêmes coordonnées
	// et on le definit comme un noeud feuille

	if width < 2 && height < 2 {
		n.content = t[topLeftY][topLeftX]
		n.isLeaf = true
		return &n
	}

	//tailles des noeuds enfants qui seront créés
	newWidth := width / 2
	newWidth2 := width - newWidth
	newHeight := height / 2
	newHeight2 := height - newHeight

	//création des noeuds enfants
	TL := makeNode(topLeftX, topLeftY, newWidth, newHeight, t)
	TR := makeNode(topLeftX+newWidth, topLeftY, newWidth2, newHeight, t)
	BL := makeNode(topLeftX, topLeftY+newHeight, newWidth, newHeight2, t)
	BR := makeNode(topLeftX+newWidth, topLeftY+newHeight, newWidth2, newHeight2, t)

	//systeme de réduction

	if TL.isLeaf && TR.isLeaf && BL.isLeaf && BR.isLeaf {
		//si tous les enfants ont le meme contenu, on les fusionne et le noeud devient une feuille
		if BL.width > 0 && BL.height > 0 && TR.width > 0 && TR.height > 0 && BL.content == BR.content && TR.content == BR.content && TL.content == BR.content {
			n.height = TL.height + BL.height
			n.width = TL.width + TR.width
			n.content = t[topLeftY][topLeftX]
			n.isLeaf = true
			return &n
		}
		//si les deux enfants du bas ont le meme contenu, on les fusionne et le noeud devient une feuille
		if BL.width > 0 && BL.height > 0 && BL.content == BR.content && !(TR.width > 0 && TR.height > 0) {
			n.width = BL.width + BR.width
			n.content = BR.content
			n.isLeaf = true
			return &n
		}
		//si les deux enfants de droit ont le meme contenu, on les fusionne et le noeud devient une feuille
		if TR.width > 0 && TR.height > 0 && TR.content == BR.content && !(BL.width > 0 && BL.height > 0) {
			n.height = TR.height + BR.height
			n.content = BR.content
			n.isLeaf = true
			return &n
		}
	}

	// Association des enfants au noeud courant
	n.topLeftNode = TL
	n.topRightNode = TR
	n.bottomLeftNode = BL
	n.bottomRightNode = BR

	return &n
}
