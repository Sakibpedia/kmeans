package main

import (
	"math"
	"testing"
)

func TestKMeansSeparatedClusters(t *testing.T) {
	points := [][2]float64{{0, 0}, {1, 1}, {10, 10}, {11, 11}}
	centres := kMeans(points, 2, 50)
	if len(centres) != 2 {
		t.Fatalf("expected 2 centres, got %d", len(centres))
	}
	first := centres[0][0] + centres[0][1]
	second := centres[1][0] + centres[1][1]
	if math.Abs(first-second) < 5 {
		t.Fatalf("centres did not separate: %v", centres)
	}
}

func TestKMeansInvalidK(t *testing.T) {
	if kMeans([][2]float64{{1, 2}}, 3, 10) != nil {
		t.Fatal("k larger than data should fail")
	}
}
