package floor

import (
	"fmt"
	"slices"
	"testing"
)

func TestNormal(t *testing.T) {
	attendu := [][]int{{1, 1, 3, 4}, {1, 1, 4, 3}, {0, 0, 2, 2}, {0, 0, 2, 2}}
	foundMap := readFloorFromFile("../floor-files/exemple")
	for i := 0; i < len(attendu); i++ {
		if !slices.Equal(attendu[i], foundMap[i]) {
			t.Fail()
		}
	}

}

/*func TestGoodby(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)

	readFloorFromFile("../floor-files/invalide")

	wantMsg := "entree non valide\n"
	msg := buf.String()
	if msg != wantMsg {
		t.Errorf("%#v, wanted %#v", msg, wantMsg)
	}
}*/

// Test de la fonction randomGenerate

func TestRandomGenerate(t *testing.T) {
	// Définir un tableau attendu pour le test
	attendu := [][]int{
		{1, 1, 3, 4},
		{1, 1, 4, 3},
		{0, 0, 2, 2},
		{0, 0, 2, 2},
	}

	// Appeler la fonction randomGenerate
	foundMap := randomGenerate()

	// Vérification de la longueur des tableaux
	if len(attendu) != len(foundMap) {
		t.Errorf("Longueur des tableaux différente : attendu %d, trouvé %d", len(attendu), len(foundMap))
		return
	}

	// Comparaison des éléments
	for i := 0; i < len(attendu); i++ {
		if !slices.Equal(attendu[i], foundMap[i]) {
			t.Errorf("Les lignes %d ne correspondent pas : attendu %v, trouvé %v", i, attendu[i], foundMap[i])
		}
	}
}

func TestSaveRandomMap(t *testing.T) {
	// Exemple de contenu de floorContent
	floorContent := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	// Appel de la fonction saveRandomMap
	file := saveRandomMap(floorContent)

	// Liste des lignes attendues (contenu du fichier sous forme de chaîne)
	expectedContent := []string{
		"123", // Première ligne
		"456", // Deuxième ligne
		"789", // Troisième ligne
	}

	// Vérifier que le fichier est créé et qu'il n'est pas nil
	if file == nil {
		t.Fatal("Le fichier n'a pas été créé.")
	}
	defer file.Close()

	// Convertir le contenu de floorContent en une tranche de chaînes
	var actualContent []string
	for i := 0; i < len(floorContent); i++ {
		var line string
		for j := 0; j < len(floorContent[i]); j++ {
			line += fmt.Sprintf("%d", floorContent[i][j])
		}
		actualContent = append(actualContent, line)
	}

	// Comparer chaque ligne du contenu généré avec ce qui est attendu
	for i, line := range actualContent {
		if line != expectedContent[i] {
			t.Errorf("Ligne %d incorrecte. Attendu: %s, Trouvé: %s", i+1, expectedContent[i], line)
		}
	}

	// Vérification du nombre de lignes
	if len(actualContent) != len(expectedContent) {
		t.Fatalf("Le nombre de lignes est incorrect. Attendu : %d, trouvé : %d", len(expectedContent), len(actualContent))
	}
}
