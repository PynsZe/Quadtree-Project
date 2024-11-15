package floor

import (
	"bufio"
	"log"
	"os"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/quadtree"
)

// Init initialise les structures de données internes de f.
func (f *Floor) Init() {
	f.content = make([][]int, configuration.Global.NumTileY)
	for y := 0; y < len(f.content); y++ {
		f.content[y] = make([]int, configuration.Global.NumTileX)
	}

	switch configuration.Global.FloorKind {
	case FromFileFloor:
		f.fullContent = readFloorFromFile(configuration.Global.FloorFile)
	case QuadTreeFloor:
		f.quadtreeContent = quadtree.MakeFromArray(readFloorFromFile(configuration.Global.FloorFile))
	}
}

// lecture du contenu d'un fichier représentant un terrain
// pour le stocker dans un tableau
func readFloorFromFile(fileName string) (floorContent [][]int) {

	// Ouverture du fichier
	var floorFile *os.File
	var err error

	floorFile, err = os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}

	// Préparation lecture
	var scanner *bufio.Scanner
	scanner = bufio.NewScanner(floorFile)

	//lecture des lignes du fichier
	for scanner.Scan() {
		//creation tableau
		var tabTemp = make([]int, 0, len(scanner.Text()))

		//charactere par charactere
		for i := 0; i < len(scanner.Text()); i++ {

			// ajout de la valeur i au tableau temporaire
			tabTemp = append(tabTemp, int(scanner.Text()[i]-48)) // scanner.text[i] -> charactère i de la ligne lu
			// -48 car 0 en ascii correspond a "48", 1 à 49, ...
		}
		floorContent = append(floorContent, tabTemp)
	}
	return floorContent
}
