package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
	"strings"
)

func GetInput(filename string) string {
	var buf strings.Builder
	file, err := os.Open(filename)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		buf.WriteString(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Failed to read %s: %v", filename, err)
	}
	return buf.String()
}

type Waypoint struct {
	Color string
	Index int
	Slug  string
}

func GetDistanceToNextWayPoint(current Waypoint, target Waypoint) int {
	var distance int

	if current.Index == target.Index {
		distance = 6
	}

	if current.Index < target.Index {
		distance = target.Index - current.Index
	}

	if current.Index > target.Index {
		distance = 6 - (current.Index - target.Index)
	}

	return distance
}

func Visualize(current Waypoint, target Waypoint, distance int) {
	s := "roygbvroygbv"
	var line strings.Builder
	for c := range s {
		if string(s[c]) == current.Slug {
			line.WriteString("^")
			break
		} else {
			line.WriteString(" ")
		}
	}
	count := 1
	sub := s[current.Index+1:]
	for c := range sub {
		line.WriteString(strconv.Itoa(count))
		count++
		if string(sub[c]) == target.Slug {
			break
		}
	}
	log.Printf("On: %s | Target: %s | Distance: %d\n\troygbvroygbv\n\t%s", current.Color, target.Color, distance, line.String())
}

func Travese(program string) int {
	traveled := 0
	waypoints := map[string]Waypoint{
		"r": {Color: "red", Index: 0, Slug: "r"},
		"o": {Color: "orange", Index: 1, Slug: "o"},
		"y": {Color: "yellow", Index: 2, Slug: "y"},
		"g": {Color: "green", Index: 3, Slug: "g"},
		"b": {Color: "blue", Index: 4, Slug: "b"},
		"v": {Color: "violet", Index: 5, Slug: "v"},
	}
	current := waypoints["r"]
	for _, instruction := range program {
		target := waypoints[string(instruction)]
		distance := GetDistanceToNextWayPoint(current, target)
		Visualize(current, target, distance)
		traveled += distance
		current = target
	}
	return traveled
}

func main() {
	program := GetInput("input.txt")
	log.Printf("Distance traveled: %d", Travese(program))
}
