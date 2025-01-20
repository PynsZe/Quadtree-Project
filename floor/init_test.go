package floor

import (
	"slices"
	"testing"
)

func TestNormal(t *testing.T) {
	attendu := [][]int{{1, 1, 3, 4}, {1, 1, 4, 3}, {0, 0, 2, 2}, {0, 0, 2, 2}}
	foundMap := readFloorFromFile("../floor-files/floor-file_test/exemple")
	for i := 0; i < len(attendu); i++ {
		if !slices.Equal(attendu[i], foundMap[i]) {
			t.Fail()
		}
	}
}

func TestInvalide(t *testing.T) {
	foundMap := readFloorFromFile("../floor-files/floor-file_test/invalide")
	if len(foundMap) != 0 {
		t.Errorf("Expected empty map, got %v", foundMap)
	}
}

func TestEmptyFile(t *testing.T) {
	foundMap := readFloorFromFile("../floor-files/floor-file_test/empty")
	if len(foundMap) != 0 {
		t.Errorf("Expected empty map, got %v", foundMap)
	}
}

func TestNonRect(t *testing.T) {
	foundMap := readFloorFromFile("../floor-files/floor-file_test/NonRect")
	if len(foundMap) != 0 {
		t.Errorf("Expected empty map, got %v", foundMap)
	}
}
