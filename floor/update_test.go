package floor

import (
	"slices"
	"testing"
)

func TestUpdateFromFileFloorNormal(t *testing.T) {
	f := &Floor{
		content: make([][]int, 3),
		fullContent: [][]int{
			{1, 2, 3, 4},
			{5, 6, 7, 8},
			{9, 10, 11, 12},
			{13, 14, 15, 16},
		},
	}

	for i := range f.content {
		f.content[i] = make([]int, 3)
	}

	f.updateFromFileFloor(0, 0)
	expectedContent := [][]int{
		{1, 2, 3},
		{5, 6, 7},
		{9, 10, 11},
	}
	if !areSlicesEqual(f.content, expectedContent) {
		t.Errorf("Expected content to be %v, but got %v", expectedContent, f.content)
	}
}

func TestUpdateFromFileFloorWithOffset(t *testing.T) {
	f := &Floor{
		content: make([][]int, 3),
		fullContent: [][]int{
			{1, 2, 3, 4},
			{5, 6, 7, 8},
			{9, 10, 11, 12},
			{13, 14, 15, 16},
		},
	}

	for i := range f.content {
		f.content[i] = make([]int, 3)
	}

	f.updateFromFileFloor(1, 1)
	expectedContent := [][]int{
		{6, 7, 8},
		{10, 11, 12},
		{14, 15, 16},
	}
	if !areSlicesEqual(f.content, expectedContent) {
		t.Errorf("Expected content to be %v, but got %v", expectedContent, f.content)
	}
}

func TestUpdateFromFileFloorWithOutOfBoundsCoordinates(t *testing.T) {
	f := &Floor{
		content: make([][]int, 3),
		fullContent: [][]int{
			{1, 2, 3, 4},
			{5, 6, 7, 8},
			{9, 10, 11, 12},
			{13, 14, 15, 16},
		},
	}

	for i := range f.content {
		f.content[i] = make([]int, 3)
	}

	f.updateFromFileFloor(-1, -1)
	expectedContent := [][]int{
		{-1, -1, -1},
		{-1, 1, 2},
		{-1, 5, 6},
	}
	if !areSlicesEqual(f.content, expectedContent) {
		t.Errorf("Expected content to be %v, but got %v", expectedContent, f.content)
	}
}

func areSlicesEqual(a, b [][]int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !slices.Equal(a[i], b[i]) {
			return false
		}
	}
	return true
}
