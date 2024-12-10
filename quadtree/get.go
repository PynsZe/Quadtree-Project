package quadtree

// GetContent remplit le tableau contentHolder (qui représente
// un terrain dont la case le plus en haut à gauche a pour coordonnées
// (topLeftX, topLeftY)) à partir du qadtree q.
func (q Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {
	// TODO
	//regarde si c'est une feuille : si oui remplir le tableau, sinon continuer de parcourir l'arbre
	if q.root.isLeaf == true {

		fill_array()
		return
	} else {

	}
}

func (n node) fill_array(content, height, width, topLeftX, topLeftY int, contentHolder [][]int) {
	contentHolder[height][width] = content
}
