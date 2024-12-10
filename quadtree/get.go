package quadtree

// GetContent remplit le tableau contentHolder (qui représente
// un terrain dont la case le plus en haut à gauche a pour coordonnées
// (topLeftX, topLeftY)) à partir du qadtree q.

func (q Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {
	// TODO
	content := q.root.content
	xTop := q.root.topLeftX
	yTop := q.root.topLeftY
	width := q.root.width
	height := q.root.height
	//regarde si c'est une feuille : si oui remplir le tableau, sinon continuer de parcourir l'arbre
	if q.root.isLeaf {
		fill_array(content, height, width, xTop, yTop, contentHolder)
	}
	q.root = q.root.bottomLeftNode
	q.GetContent(xTop, yTop, contentHolder)
}

func fill_array(content, height, width, topLeftX, topLeftY int, contentHolder [][]int) (contHolder [][]int) {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			contentHolder[topLeftY+y][topLeftX+x] = content
		}
	}
	return
}
