package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func GetInput(filename string) ([][]int, []string) {
	var numbers [][]int
	var operations []string
	file, err := os.Open(filename)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var lines [][]string
	for scanner.Scan() {
		s := strings.Split(scanner.Text(), " ")
		var filtered []string
		for _, v := range s {
			if v != "" {
				filtered = append(filtered, v)
			}
		}
		lines = append(lines, filtered)
	}
	for i, l := range lines {
		var temp []int
		if i == len(lines)-1 {
			for _, c := range l {
				operations = append(operations, c)
			}
			continue
		}
		for _, c := range l {
			n, _ := strconv.Atoi(string(c))
			temp = append(temp, n)
		}
		numbers = append(numbers, temp)
	}
	return numbers, operations
}

func Solve(numbers [][]int, operations []string) int {
	sum := 0
	for i := range numbers[0] {
		result := 0
		for k, j := range numbers {
			if k == 0 {
				result = j[i]
				continue
			}
			switch operations[i] {
			case "*":
				result = result * j[i]
			case "+":
				result = result + j[i]
			default:
				log.Fatalf("Unhandled operation: %s", string(operations[i]))
			}
		}
		sum += result
	}
	return sum
}

func main() {
	numbers, operations := GetInput("input.txt")
	solution1 := Solve(numbers, operations)
	fmt.Println(solution1)
}
