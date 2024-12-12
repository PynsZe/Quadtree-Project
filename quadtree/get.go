package quadtree

// GetContent remplit le tableau contentHolder (qui représente
// un terrain dont la case le plus en haut à gauche a pour coordonnées
// (topLeftX, topLeftY)) à partir du qadtree q.

func (q Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {
	Height := q.root.height
	Width := q.root.width
	q.root.parcourt(Height, Width, topLeftX, topLeftY, contentHolder)
	return
}

func (n node) parcourt(height, width, topLeftX, topLeftY int, contentHolder [][]int) {
	if !n.isLeaf {
		n.topLeftNode.parcourt(height, width, topLeftX, topLeftY, contentHolder)
		n.topRightNode.parcourt(height, width, topLeftX, topLeftY, contentHolder)
		n.bottomLeftNode.parcourt(height, width, topLeftX, topLeftY, contentHolder)
		n.bottomRightNode.parcourt(height, width, topLeftX, topLeftY, contentHolder)
	} else {
		fill_array(n.content, n.height, n.width, n.topLeftX, n.topLeftY, contentHolder)
	}
	return

}

func fill_array(content, height, width, topLeftX, topLeftY int, contentHolder [][]int) (contentHolderUpdate [][]int) {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			contentHolder[topLeftY+y][topLeftX+x] = content
		}
	}
	return
}
