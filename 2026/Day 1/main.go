package main

import (
	"bufio"
	"cmp"
	"log"
	"os"
	"slices"
	"strconv"
)

func GetInput(filename string) map[int]int {
	data := make(map[int]int)
	file, err := os.Open(filename)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatalf("Not a number: %v", err)
		}
		data[num]++
	}
	return data
}

type Container struct {
	ID    int
	Count int
}

type SortOrder int

const (
	MostCommon SortOrder = iota
	LeastCommon
)

func GetCommonIDs(data map[int]int, top int, order SortOrder) []Container {
	containers := make([]Container, 0, len(data))
	for k, v := range data {
		containers = append(containers, Container{ID: k, Count: v})
	}
	slices.SortFunc(containers, func(a, b Container) int {
		if order == MostCommon {
			return cmp.Compare(b.Count, a.Count)
		} else {
			return cmp.Compare(a.Count, b.Count)
		}
	})
	result := containers[:top]
	// NOTE: We have either the most or least common
	// IDs at this stage - we always sort them in decending order
	slices.SortFunc(result, func(a, b Container) int {
		return cmp.Compare(b.ID, a.ID)
	})
	return result
}

func GetProduct(data []Container) int {
	result := 1
	for _, v := range data {
		result = result * v.ID
	}
	return result
}

func main() {
	data := GetInput("input.txt")
	top3 := GetCommonIDs(data, 3, MostCommon)
	last3 := GetCommonIDs(data, 3, LeastCommon)
	topProduct := GetProduct(top3)
	lastProduct := GetProduct(last3)
	log.Printf("Most Common: %v", topProduct)
	log.Printf("Least Common: %v", lastProduct)
}
