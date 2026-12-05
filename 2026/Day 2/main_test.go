package main

import "testing"

func TestGetDistanceToNextWayPoint(t *testing.T) {
	tests := []struct {
		name    string
		current Waypoint
		target  Waypoint
		want    int
	}{
		{
			name: "Red to Red",
			current: Waypoint{
				Color: "red",
				Index: 0,
				Slug:  "r",
			},
			target: Waypoint{
				Color: "red",
				Index: 0,
				Slug:  "r",
			},
			want: 6,
		},
		{
			name: "Blue to Yellow",
			current: Waypoint{
				Color: "blue",
				Index: 4,
				Slug:  "b",
			},
			target: Waypoint{
				Color: "yellow",
				Index: 2,
				Slug:  "y",
			},
			want: 4,
		},
		{
			name: "Yellow to Blue",
			current: Waypoint{
				Color: "yellow",
				Index: 2,
				Slug:  "y",
			},
			target: Waypoint{
				Color: "blue",
				Index: 4,
				Slug:  "b",
			},
			want: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetDistanceToNextWayPoint(tt.current, tt.target)
			if got != tt.want {
				t.Errorf("GetDistanceToNextWayPoint() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTravese(t *testing.T) {
	tests := []struct {
		name    string
		program string
		want    int
	}{
		{
			name:    "Test 1",
			program: "roygbv",
			want:    11,
		},
		{
			name:    "Test 2",
			program: "vbgyor",
			want:    30,
		},
		{
			name:    "Test 3",
			program: "vvvvvv",
			want:    35,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Travese(tt.program)
			if got != tt.want {
				t.Errorf("Travese() = %v, want %v", got, tt.want)
			}
		})
	}
}
