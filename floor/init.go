package floor

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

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
			f.quadtreeContent = quadtree.MakeFromArray(randomGenerate())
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
			tileName = int(readLine[i]) - 48
			tabTemp = append(tabTemp, tileName)
			if tileName < 0 || tileName > 4 {
				floorContent = [][]int{}
				log.Print("Le fichier contient des characters non autorisés")
				return
			}
		}
		floorContent = append(floorContent, tabTemp)

	}
	for i := 0; i < len(floorContent); i++ {
		if len(floorContent[0]) != len(floorContent[i]) {
			log.Print("La matrice n'est pas carrée")
			floorContent = [][]int{}
			return
		}
	}
	return floorContent
}

func randomGenerate() (floorContent [][]int) {
	floorContent = make([][]int, configuration.Global.NumTileY)
	for i := 0; i < len(floorContent); i++ {
		floorContent[i] = make([]int, configuration.Global.NumTileX)
		for j := 0; j < len(floorContent); j++ {
			floorContent[i][j] = rand.Intn(5)
		}
	}
	if configuration.Global.SaveMap {
		saveRandomMap(floorContent)
	}
	return
}

func saveRandomMap(floorContent [][]int) *os.File {
	//creation fichier
	var floorFile *os.File
	var err error
	var fileName string = "../floor-files/save"
	floorFile, err = os.Create(fileName)
	if err != nil {
		log.Fatal(err)
	}

	// ajout du contenu de floorcontent vers le fichier SavedMap
	for i := 0; i < len(floorContent); i++ {
		for j := 0; j < len(floorContent); j++ {
			_, err = fmt.Fprint(floorFile, strconv.Itoa(floorContent[i][j]))
			if err != nil {
			}
		}
		_, err = fmt.Fprint(floorFile, "\n")
		if err != nil {
			log.Fatal(err)
		}
	}
	return floorFile
}
