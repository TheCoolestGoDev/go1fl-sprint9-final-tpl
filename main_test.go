package main

// Пишите тесты в этом файле
import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{"positive size", 10, 10},
		{"zero size", 0, 0},
		{"negative size", -5, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.expected {
				t.Errorf("generateRandomElements(%d) length = %d, want %d", tt.size, len(got), tt.expected)
			}

			for i, v := range got {
				if v < 0 {
					t.Errorf("generateRandomElements(%d): element at %d is negative (%d)", tt.size, i, v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"positive numbers", []int{3, 5, 9, 1, 6}, 9},
		{"all same", []int{7, 7, 7, 7}, 7},
		{"descending order", []int{10, 8, 6, 4, 2}, 10},
		{"with zero", []int{0, 2, 5}, 5},
		{"negative numbers (edge case)", []int{-5, -1, -3}, -1},
		{"mixed negative and positive", []int{-10, 5, -3, 8}, 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.expected {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{99}, 99},
		{"less than CHUNKS elements", []int{10, 20, 5, 30, 15}, 30},
		{"exactly CHUNKS elements", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"multiple of CHUNKS", []int{10, 20, 30, 40, 50, 60, 70, 80, 15, 25, 35, 45, 55, 65, 75, 85}, 85},
		{"not multiple of CHUNKS", []int{5, 10, 15, 20, 25, 30, 35, 40, 45, 100}, 100},
		{"all same values", []int{5, 5, 5, 5, 5, 5, 5, 5, 5, 5}, 5},
		{"negative and positive", []int{-10, -5, 0, 5, 10, 7, -1, 2}, 10},
		{"large slice", generateRandomElements(1_000_000), 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var expected int
			if tt.name == "large slice" {
				expected = maximum(tt.data)
			} else {
				expected = tt.expected
			}
			got := maxChunks(tt.data)
			if got != expected {
				t.Errorf("maxChunks() = %d, want %d", got, expected)
			}
		})
	}
}
