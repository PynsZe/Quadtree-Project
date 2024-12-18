package quadtree

// MakeFromArray construit un quadtree représentant un terrain
// étant donné un tableau représentant ce terrain.
func MakeFromArray(floorContent [][]int) (q Quadtree) {
	// TODO

	q.height = len(floorContent)
	q.width = len(floorContent[0])
	q.root = makeNode(0, 0, q.width, q.height, floorContent)

	return q
}

func makeNode(topLeftX, topLeftY, width, height int, t [][]int) *node {

	var n node
	n.topLeftX = topLeftX
	n.topLeftY = topLeftY
	n.width = width
	n.height = height

	//si c'est plus divisible par 2 on retourne le node
	if width <= 1 && height <= 1 {
		n.content = t[topLeftY][topLeftX]
		n.isLeaf = true
		return &n
	}

	newWidth := width / 2
	newWidth2 := width - newWidth
	newHeight := height / 2
	newHeight2 := height - newHeight

	TL := makeNode(topLeftX, topLeftY, newWidth, newHeight, t)
	TR := makeNode(topLeftX+newWidth, topLeftY, newWidth2, newHeight, t)
	BL := makeNode(topLeftX, topLeftY+newHeight, newWidth, newHeight2, t)
	BR := makeNode(topLeftX+newWidth, topLeftY+newHeight, newWidth2, newHeight2, t)

	if TL.isLeaf && TR.isLeaf && BL.isLeaf && BR.isLeaf {
		if BL.width >= 1 && BL.height >= 1 && TR.width >= 1 && TR.height >= 1 && BL.content == BR.content && TR.content == BR.content && TL.content == BR.content {
			n.height = TL.height + BL.height
			n.width = TL.width + TR.width
			n.content = t[topLeftY][topLeftX]
			n.isLeaf = true
			return &n
		}
		if BL.width >= 1 && BL.height >= 1 && BL.content == BR.content && !(TR.width >= 1 && TR.height >= 1) {
			n.width = BL.width + BR.width
			n.content = BR.content
			n.isLeaf = true
			return &n
		}
		if TR.width >= 1 && TR.height >= 1 && TR.content == BR.content && !(BL.width >= 1 && BL.height >= 1) {
			n.height = TR.height + BR.height
			n.content = BR.content
			n.isLeaf = true
			return &n
		}
	}

	n.topLeftNode = TL
	n.topRightNode = TR
	n.bottomLeftNode = BL
	n.bottomRightNode = BR

	return &n
}
