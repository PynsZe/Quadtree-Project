package quadtree

//import "fmt"

// GetContent remplit le tableau contentHolder (qui représente
// un terrain dont la case le plus en haut à gauche a pour coordonnées
// (topLeftX, topLeftY)) à partir du qadtree q.

func (q Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {

	heightCutedQuadtree := len(contentHolder)
	widthCutedQuadtree := len(contentHolder[0])

	//fmt.Println(topLeftX, topLeftY, heightCutedQuadtree, widthCutedQuadtree)

	/*noeud qui seront dans contentHolder
	crée un tableau de tableau de tableau  [ [ [couple de coo][couple de coo] ]
										     [ [couple de coo][couple de coo] ] ]*/
	nodes := NodesToFind(heightCutedQuadtree, widthCutedQuadtree, topLeftX, topLeftY)
	//cherche le noeud i contenue dans nodeToFind
	for y := 0; y < heightCutedQuadtree; y++ {
		for x := 0; x < widthCutedQuadtree; x++ {
			xNodeToFind := nodes[y][x][0]
			yNodeToFound := nodes[y][x][1]

			//si le noeud existe, on recherche le noeud et on change la valeur/les valeurs
			//ayant les coo et les dims du noeud dans contentHolder par le content du noeud
			exist := Exist(xNodeToFind, yNodeToFound, q.root.height, q.root.width)
			if exist {
				_, nodeFound := q.root.SearchNode(heightCutedQuadtree, widthCutedQuadtree, xNodeToFind, yNodeToFound)
				if nodeFound.height <= 1 || nodeFound.width <= 1 {
					FillArrayForOne(nodeFound.content, xNodeToFind, yNodeToFound, topLeftX, topLeftY, contentHolder)
				} else {
					isFilled := IsFilled(nodeFound.topLeftX-topLeftX, nodeFound.topLeftY, contentHolder)
					if !isFilled {
						FillArray(nodeFound.content, nodeFound.height, nodeFound.width, xNodeToFind, yNodeToFound, topLeftX, topLeftY, contentHolder)
					}
				}
			}
		}
	}

	// toutes les valeurs qui n'ont pas été remplis sont des 0
	// on les remplacent par des -1
	for y := 0; y < heightCutedQuadtree; y++ {
		for x := 0; x < widthCutedQuadtree; x++ {
			if contentHolder[y][x] == 0 {
				contentHolder[y][x] = -1
			}
		}
	}
	//fmt.Println(contentHolder)
	return
}

//parourt l'arbre pour trouver le noeud de coo topLeftX et topleftY
// Si trouvé, renvoi true et un pointeur sur le noeud
//sinon, found = false

func (n node) SearchNode(height, width, topLeftXNode, topLeftYNode int) (found bool, searchedNode *node) {

	//si le noeud a les bonnes coords, que c'est une feuille et qu'il fait au moins une taille de 1*1
	//on return true et l'adresse du noeud
	// sinon, si c'est une autre feuille, return false et un noeud vide
	// sinon on continue la recherche dans les sous-arbres
	if n.topLeftX == topLeftXNode && n.topLeftY == topLeftYNode && n.isLeaf && n.height > 0 && n.width > 0 {
		return true, &n
	} else {
		if n.isLeaf {
			return false, searchedNode
		}
		found, searchedNode = n.topLeftNode.SearchNode(height, width, topLeftXNode, topLeftYNode)
		if found {
			return true, searchedNode
		}
		found, searchedNode = n.topRightNode.SearchNode(height, width, topLeftXNode, topLeftYNode)
		if found {
			return true, searchedNode
		}
		found, searchedNode = n.bottomLeftNode.SearchNode(height, width, topLeftXNode, topLeftYNode)
		if found {
			return true, searchedNode
		}
		found, searchedNode = n.bottomRightNode.SearchNode(height, width, topLeftXNode, topLeftYNode)
		if found {
			return true, searchedNode
		}
	}
	return false, n.bottomLeftNode
}

//Permet d'avoir les coordonnées des differents noeuds à trouver pour remplir contentHolder
// en fonction de la position de topLeftX, topLeftY, heightQuadtree et widthQuadtree

// crée un tableau de tableau de tableau rempli de zero
func NodesToFind(height, width, topLeftX, topLeftY int) (nodes [][][]int) {
	temp := make([][][]int, height)
	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			temp[i] = append(temp[i], make([]int, 2))
		}
	}
	nodes = temp

	//rempli le tableau avec les coordonnées des noeuds a trouver
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			nodes[y][x][0] = topLeftX + x
			nodes[y][x][1] = topLeftY + y
		}
	}
	return nodes
}

// determine si le noeud recherché existe
func Exist(xNodeToFound, yNodeToFound, heightFullQuadtree, widthFullQuadtree int) bool {
	if xNodeToFound < 0 || yNodeToFound < 0 || xNodeToFound >= widthFullQuadtree || yNodeToFound >= heightFullQuadtree {
		return false
	} else {
		return true
	}
}

func IsFilled(x, y int, contentHolder [][]int) bool {
	if contentHolder[y][x] == 0 {
		return false
	}
	return true
}

// remplie contentHolder en fonction du contenue renvoyé, des coo du noeud
// (pour NoReduction)
func FillArrayForOne(content, topLeftX, topLeftY, topLeftXRoot, topLeftYRoot int, contentHolder [][]int) {

	contentHolder[topLeftY-topLeftYRoot][topLeftX-topLeftXRoot] = content

}

// remplie contentHolder en fonction du contenue renvoyé, des coo du noeud et de sa taille
// (pour Reduction)
// pas encore implémenté !
func FillArray(content, height, width, topLeftX, topLeftY, topLeftXRoot, topLeftYRoot int, contentHolder [][]int) {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			contentHolder[topLeftY-topLeftYRoot+y][topLeftX-topLeftXRoot+x] = content
		}
	}
}
