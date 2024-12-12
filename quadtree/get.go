package quadtree

// GetContent remplit le tableau contentHolder (qui représente
// un terrain dont la case le plus en haut à gauche a pour coordonnées
// (topLeftX, topLeftY)) à partir du qadtree q.

func (q Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {
	// TODO
	q.parcour(topLeftX, topLeftY, contentHolder)
	q.root = q.root.topLeftNode
	return
}

func (q Quadtree) parcour(topLeftX, topLeftY int, contentHolder [][]int) {
	if q.root.isLeaf {
		fill_array(q.root.content, q.root.height, q.root.width, topLeftX, topLeftY, contentHolder)
		return
	} else {
		q.root = q.root.topLeftNode
		q.GetContent(topLeftX, topLeftY, contentHolder)
		q.GetContent(topLeftX, topLeftY, contentHolder)
		q.GetContent(topLeftX, topLeftY, contentHolder)
		q.GetContent(topLeftX, topLeftY, contentHolder)
	}
}

func fill_array(content, height, width, topLeftX, topLeftY int, contentHolder [][]int) (contHolder [][]int) {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			contentHolder[topLeftY+y][topLeftX+x] = content
		}
	}
	return
}
