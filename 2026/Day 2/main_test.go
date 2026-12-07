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

func TestGetNextFurthestWaypoint(t *testing.T) {
	tests := []struct {
		name     string
		waypoint Waypoint
		data     map[string]int
		want     string
		wantErr  bool
	}{
		{
			name: "Test",
			waypoint: Waypoint{
				Color:         "red",
				Index:         0,
				Slug:          "r",
				FurthestOrder: "roygbv",
			},
			data: map[string]int{
				"b": 1,
				"g": 1,
				"r": 1,
				"v": 3,
			},
			want:    "r",
			wantErr: false,
		},
		{
			name: "Test",
			waypoint: Waypoint{
				Color:         "red",
				Index:         0,
				Slug:          "r",
				FurthestOrder: "roygbv",
			},
			data: map[string]int{
				"b": 0,
				"g": 0,
				"r": 0,
				"v": 0,
			},
			want:    "r",
			wantErr: true,
		},
		{
			name: "Test",
			waypoint: Waypoint{
				Color:         "red",
				Index:         0,
				Slug:          "r",
				FurthestOrder: "roygbv",
			},
			data: map[string]int{
				"b": 1,
				"g": 1,
				"r": 0,
				"v": 3,
			},
			want:    "g",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := GetNextFurthestWaypoint(tt.waypoint, tt.data)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetNextFurthestWaypoint() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetNextFurthestWaypoint() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("GetNextFurthestWaypoint() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetLongestPath(t *testing.T) {
	tests := []struct {
		name    string
		program string
		want    string
	}{
		{
			name:    "Test",
			program: "vrvbvg",
			want:    "rvvvbg",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetLongestPath(tt.program)
			if got != tt.want {
				t.Errorf("GetFurthestInstruction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTraverseLongestProgram(t *testing.T) {
	tests := []struct {
		name    string
		program string
		want    int
	}{
		{
			name:    "Test",
			program: "vrvbvg",
			want:    33,
		},
		{
			name:    "Test",
			program: "groovyyoyo",
			want:    55,
		},
		{
			name:    "Test",
			program: "roygbvroygbvroygbv",
			want:    103,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			new_program := GetLongestPath(tt.program)
			got := Travese(new_program)
			if got != tt.want {
				t.Errorf("TraverseLongestProgram() = %v, want %v", got, tt.want)
			}
		})
	}
}
