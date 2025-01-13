<<<<<<< HEAD
package floor

import (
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
=======
import (
	"testing"
)

func TestreadFloorFromFile(t *testing.T) {

}
>>>>>>> 593adc3c88737b7ef1ba7c11a6cbc8f32421ac8a
