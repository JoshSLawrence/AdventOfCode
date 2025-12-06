package main

import (
	"testing"
)

var testOperations = []string{"*", "+", "*", "+"}
var testInput = [][]int{
	{123, 328, 51, 64},
	{45, 64, 387, 23},
	{6, 98, 215, 314},
}

func TestPart1Cases(t *testing.T) {
	expected := 4277556
	result := Solve(testInput, testOperations)
	if result != expected {
		t.Errorf("Expected: %d | Received: %d", expected, result)
	}
}
