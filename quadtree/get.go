package quadtree

// GetContent remplit le tableau contentHolder (qui représente
// un terrain dont la case le plus en haut à gauche a pour coordonnées
// (topLeftX, topLeftY)) à partir du qadtree q.

// parcourt le tableau de tableau et le rempli en fontion du contenu trouvé dans le tableau
func (q Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {

	//si le tableau est vide on le return
	if len(contentHolder) == 0 {
		return
	}
	// on parcourt le tableau en hauteur et largeur et on remplace les valeurs trouvées par searchContentForCoord
	for y := 0; y < len(contentHolder); y++ {
		for x := 0; x < len(contentHolder[y]); x++ {
			xNode, yNode := topLeftX+x, topLeftY+y
			// Recherche le contenu correspondant dans le quadtree et le place dans contentHolder
			contentHolder[y][x] = q.root.searchContentForCoord(xNode, yNode)
		}
	}
}

//parourt l'arbre pour trouver le content du noeud de coo topLeftX et topleftY
func (n node) searchContentForCoord(xNode, yNode int) int {

	// Vérifie si les coordonnées xNode, yNode se trouvent à l'intérieur du noeud actuel
	if !(xNode >= n.topLeftX && xNode <= n.topLeftX+(n.width-1) && yNode >= n.topLeftY && yNode <= n.topLeftY+(n.height-1)) {
		return -1
	}
	// Si le noeud est une feuille, on retourne son contenu
	if n.isLeaf {
		return n.content
	}
	// Si le noeud n'est pas une feuille, on parcourt ses enfants pour trouver la coordonnée dans une feuille
	contentNode := n.topLeftNode.searchContentForCoord(xNode, yNode)
	if contentNode != -1 {
		return contentNode
	}
	contentNode = n.topRightNode.searchContentForCoord(xNode, yNode)
	if contentNode != -1 {
		return contentNode
	}
	contentNode = n.bottomLeftNode.searchContentForCoord(xNode, yNode)
	if contentNode != -1 {
		return contentNode
	}
	contentNode = n.bottomRightNode.searchContentForCoord(xNode, yNode)
	if contentNode != -1 {
		return contentNode
	}
	return n.content
}
