package quadtree

import (
	"fmt"
)

// GetContent remplit le tableau contentHolder (qui représente
// un terrain dont la case le plus en haut à gauche a pour coordonnées
// (topLeftX, topLeftY)) à partir du qadtree q.

func (q Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {

	heightCutedQuadtree := len(contentHolder)
	widthCutedQuadtree := len(contentHolder[0])

	fmt.Println(topLeftX, topLeftY, heightCutedQuadtree, widthCutedQuadtree)

	/*noeud qui seront dans contentHolder
	crée un tableau de tableau de tableau  [ [ [couple de coo][couple de coo] ]
										     [ [couple de coo][couple de coo] ] ]*/
	nodes := NodesToFind(heightCutedQuadtree, widthCutedQuadtree, topLeftX, topLeftY)
	//cherche le noeud i contenue dans nodeToFind
	for y := 0; y < heightCutedQuadtree; y++ {
		for x := 0; x < widthCutedQuadtree; x++ {
			xNodeToFind := nodes[y][x][0]
			yNodeToFind := nodes[y][x][1]

			xForContentHolder := xNodeToFind - topLeftX
			yForContentHolder := yNodeToFind - topLeftY

			//si le noeud existe, on recherche le noeud et on change la valeur/les valeurs
			//ayant les coo et les dims du noeud dans contentHolder par le content du noeud
			exist := Exist(xNodeToFind, yNodeToFind, q.root.height, q.root.width)
			isFilled := IsFilled(xForContentHolder, yForContentHolder, contentHolder)

			if exist && !isFilled {
				found, isReducted, nodeFound := q.root.SearchNode(xNodeToFind, yNodeToFind)
				fmt.Println(found)
				if nodeFound.height <= 1 && nodeFound.width <= 1 {
					FillArrayForOne(nodeFound.content, xNodeToFind, yNodeToFind, topLeftX, topLeftY, contentHolder)
				} else if !isReducted {
					FillArray(nodeFound.content, nodeFound.height, nodeFound.width, xNodeToFind, yNodeToFind, topLeftX, topLeftY, contentHolder)
				} else {
					newSizeOnX, newSizeOnY := NewSizeOfNode(topLeftX, topLeftY, nodeFound.topLeftX, nodeFound.topLeftY, nodeFound.height, nodeFound.width)
					FillArray(nodeFound.content, newSizeOnY, newSizeOnX, xNodeToFind, yNodeToFind, topLeftX, topLeftY, contentHolder)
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

func (n node) SearchNode(topLeftXNode, topLeftYNode int) (found, isReducted bool, searchedNode *node) {

	//si le noeud a les bonnes coords, que c'est une feuille et qu'il fait au moins une taille de 1*1
	//on return true et l'adresse du noeud
	// sinon, si c'est une autre feuille, return false et un noeud vide
	// sinon on continue la recherche dans les sous-arbres
	if n.topLeftX == topLeftXNode && n.topLeftY == topLeftYNode && n.isLeaf && n.height > 0 && n.width > 0 {
		return true, false, &n
	} else {

		//regarde si le noeud cherché est la reduction d'une branche
		isIn := IsSearchedNodeinCurrentNode(n.topLeftX, n.topLeftY, n.height, n.width, topLeftXNode, topLeftYNode)
		if isIn && n.isLeaf {
			return true, true, &n
		}

		if n.isLeaf {
			return false, isReducted, searchedNode
		}

		found, isReducted, searchedNode = n.topLeftNode.SearchNode(topLeftXNode, topLeftYNode)
		if found {
			return true, isReducted, searchedNode
		}

		found, isReducted, searchedNode = n.topRightNode.SearchNode(topLeftXNode, topLeftYNode)
		if found {
			return true, isReducted, searchedNode
		}

		found, isReducted, searchedNode = n.bottomLeftNode.SearchNode(topLeftXNode, topLeftYNode)
		if found {
			return true, isReducted, searchedNode
		}

		found, isReducted, searchedNode = n.bottomRightNode.SearchNode(topLeftXNode, topLeftYNode)
		if found {
			return true, isReducted, searchedNode
		}
	}
	return false, isReducted, n.bottomLeftNode
}

//Permet d'avoir les coordonnées des differents noeuds à trouver pour remplir contentHolder
// en fonction de la position de topLeftX, topLeftY, heightQuadtree et widthQuadtree

// crée un tableau de tableau de tableau rempli avec les coordonnées des noeuds a trouver
func NodesToFind(height, width, topLeftX, topLeftY int) (nodes [][][]int) {

	// Création d'un tableau de tableau de tableau vide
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
func Exist(xNodeToFound, yNodeToFind, heightFullQuadtree, widthFullQuadtree int) bool {
	if xNodeToFound < 0 || yNodeToFind < 0 || xNodeToFound >= widthFullQuadtree || yNodeToFind >= heightFullQuadtree {
		return false
	} else {
		return true
	}
}

// si le neoud est un feuille et que xNodeToFind € xCurrentNode + width & yNodeToFind € yCurrentNode + height
// alors return true
func IsSearchedNodeinCurrentNode(xCurrentNode, yCurrentNode, height, width, xNodeToFind, yNodeToFind int) bool {
	if xNodeToFind < xCurrentNode+width && yNodeToFind < yCurrentNode+height {
		return true
	} else {
		return false
	}
}

// Détermine si la case a remplir a deja été remplie
func IsFilled(x, y int, contentHolder [][]int) bool {
	return contentHolder[y][x] != 0
}

// calcul la quantité du noeud qui a été reduite
func NewSizeOfNode(topLeftXRoot, topLeftYRoot, topLeftX, topLeftY, height, width int) (sizeOnX, sizeOnY int) {
	//si le noeud a été coupé :
	var coupeSurY bool
	var coupeSurX bool

	if topLeftXRoot > topLeftX {
		coupeSurX = true
	}
	if topLeftYRoot > topLeftY {
		coupeSurY = true
	}
	if coupeSurX {
		sizeOnX = topLeftX + (width - topLeftXRoot)
	} else {
		sizeOnX = width
	}
	if coupeSurY {
		sizeOnY = topLeftY + (height - topLeftYRoot)
	} else {
		sizeOnY = height
	}
	return sizeOnX, sizeOnY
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
			exist := Exist(topLeftX-topLeftXRoot+x, topLeftY-topLeftYRoot+y, len(contentHolder), len(contentHolder[0]))
			if exist {
				contentHolder[topLeftY-topLeftYRoot+y][topLeftX-topLeftXRoot+x] = content
			}
		}
	}
}
