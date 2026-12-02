package main_test

import (
	"adventofcode"
	"slices"
	"testing"
)

func TestGetCommonIDs(t *testing.T) {
	tests := []struct {
		name string
		data map[int]int
		top  int
		want []main.Container
	}{
		{
			name: "Test Data 1",
			data: map[int]int{
				43: 5,
				45: 2,
				55: 1,
				57: 6,
				76: 4,
				78: 3,
			},
			top: 3,
			want: []main.Container{
				{ID: 76, Count: 4},
				{ID: 57, Count: 6},
				{ID: 43, Count: 5},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := main.GetCommonIDs(tt.data, tt.top)
			want := tt.want
			if !slices.Equal(got, want) {
				t.Errorf("GetCommonIDs(top=%d) = %v, want %v", tt.top, got, want)
			}
		})
	}
}

func TestGetProduct(t *testing.T) {
	tests := []struct {
		name string
		data []main.Container
		want int
	}{
		{
			name: "Test Product",
			data: []main.Container{
				{ID: 76, Count: 4},
				{ID: 57, Count: 6},
				{ID: 43, Count: 5},
			},
			want: 186276,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := main.GetProduct(tt.data)
			if got != tt.want {
				t.Errorf("GetProduct() = %v, want %v", got, tt.want)
			}
		})
	}
}
