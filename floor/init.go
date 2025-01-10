package floor

import (
	"bufio"
	"log"
	"os"
	"strconv"
	"math/rand"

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
		if configuration.Global.RandomFloor {
			f.quadtreeContent = quadtree.MakeFromArray(generate())
		} else {
			f.quadtreeContent = quadtree.MakeFromArray(readFloorFromFile(configuration.Global.FloorFile))
		}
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

	// Préparation de la lecture
	var scanner *bufio.Scanner
	scanner = bufio.NewScanner(floorFile)

	// Lecture des lignes du fichier
	for scanner.Scan() {
		var readLine string
		var tabTemp []int
		var tileName int

		for i := 0; i < len(scanner.Text()); i++ {
			readLine = scanner.Text()
			tileName, _ = strconv.Atoi(string(readLine[i]))
			tabTemp = append(tabTemp, tileName)
		}
		floorContent = append(floorContent, tabTemp)
	}

	return floorContent
}


func generate() (floorContent [][]int) {
	floorContent = make([][]int, configuration.Global.FloorHeight)
	for i := 0; i < len(floorContent); i++{
		floorContent[i] = make([]int, configuration.Global.FloorWidth)
		for j := 0; j < len(floorContent); j++{
			floorContent[i][j] = rand.Intn(5)
		}
	}
	return
}