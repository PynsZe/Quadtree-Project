package quadtree

// GetContent remplit le tableau contentHolder (qui représente
// un terrain dont la case le plus en haut à gauche a pour coordonnées
// (topLeftX, topLeftY)) à partir du qadtree q.

// parcourt le tableau de tableau et le rempli en fonction du content du noeud si il est trouvé.
func (q Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {
	if len(contentHolder) == 0 {
		return
	}
	for y := 0; y < len(contentHolder); y++ {
		for x := 0; x < len(contentHolder[y]); x++ {
			xNode, yNode := topLeftX+x, topLeftY+y
			contentHolder[y][x] = q.root.searchContentForCoord(xNode, yNode)
		}
	}
}

//parourt l'arbre pour trouver le noeud de coo topLeftX et topleftY

func (n node) searchContentForCoord(xNode, yNode int) int {

	//si le noeud de coo xNode, yNode est dans le noeud, on return le content
	//sinon -1
	if !(xNode >= n.topLeftX && xNode <= n.topLeftX+(n.width-1) && yNode >= n.topLeftY && yNode <= n.topLeftY+(n.height-1)) {
		return -1
	}
	if !n.isLeaf {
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
	}
	return n.content
}
