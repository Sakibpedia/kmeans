package main

import (
	"flag"
	"math"
)

func kMeans(points [][2]float64, k int, iterations int) [][2]float64 {
	if len(points) == 0 || k < 1 || k > len(points) {
		return nil
	}
	centroids := make([][2]float64, k)
	copy(centroids, points[:k])
	for iteration := 0; iteration < iterations; iteration++ {
		sums := make([][3]float64, k)
		for _, point := range points {
			best, bestDistance := 0, math.Inf(1)
			for index, centroid := range centroids {
				dx, dy := point[0]-centroid[0], point[1]-centroid[1]
				distance := dx*dx + dy*dy
				if distance < bestDistance {
					best, bestDistance = index, distance
				}
			}
			sums[best][0] += point[0]
			sums[best][1] += point[1]
			sums[best][2]++
		}
		for index, sum := range sums {
			if sum[2] > 0 {
				centroids[index] = [2]float64{sum[0] / sum[2], sum[1] / sum[2]}
			}
		}
	}
	return centroids
}

func main() {
	flagFile := flag.String("f", "", "input CSV")
	k := flag.Int("k", 2, "cluster count")
	flag.Parse()
	points := make([][2]float64, 0)
	for _, row := range readCSV(*flagFile) {
		if len(row) >= 2 {
			points = append(points, [2]float64{row[0], row[1]})
		}
	}
	type centre struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}
	result := make([]centre, 0)
	for _, point := range kMeans(points, *k, 50) {
		result = append(result, centre{point[0], point[1]})
	}
	outputJSON(result)
}
