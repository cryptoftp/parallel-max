package main

import (
	"math"
	"slices"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		size int
		want int
	}{
		{-1, 0},
		{0, 0},
		{1, 1},
		{1000, 1000},
	}

	for _, tt := range tests {
		data := generateRandomElements(tt.size)
		if len(data) != tt.want {
			t.Errorf("generateRandomElements(%d): длина %d, ожидалась %d", tt.size, len(data), tt.want)
		}
		for i, value := range data {
			if value <= 0 {
				t.Fatalf("generateRandomElements(%d): элемент %d равен %d, ожидалось положительное число", tt.size, i, value)
			}
		}
	}
}

func TestMaximum(t *testing.T) {
	testSearch(t, maximum)
}

func TestMaxChunks(t *testing.T) {
	testSearch(t, maxChunks)
}

func testSearch(t *testing.T, search func([]int) int) {
	t.Helper()
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"single", []int{42}, 42},
		{"first", []int{9, 4, 1}, 9},
		{"last", []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, 9},
		{"repeated", []int{3, 8, 2, 8, 4}, 8},
		{"equal", []int{5, 5, 5, 5}, 5},
		{"zero", []int{-3, 0, -4}, 0},
		{"negative", []int{-9, -1, -3}, -1},
		{"limits", []int{math.MinInt, math.MaxInt, 0}, math.MaxInt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := slices.Clone(tt.data)
			if got := search(tt.data); got != tt.want {
				t.Errorf("получено %d, ожидалось %d", got, tt.want)
			}
			if !slices.Equal(tt.data, original) {
				t.Errorf("поиск изменил исходный слайс: %v", tt.data)
			}
		})
	}
}

func TestMaxChunksBoundaries(t *testing.T) {
	// Проверяем каждую позицию максимума при всех возможных остатках от деления.
	for size := 1; size <= 2*CHUNKS+1; size++ {
		data := slices.Repeat([]int{-2}, size)
		for i := range data {
			data[i] = -1
			if got := maxChunks(data); got != -1 {
				t.Fatalf("длина %d, максимум на позиции %d: получено %d, ожидалось -1", size, i, got)
			}
			data[i] = -2
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	data := generateRandomElements(10_000_000)
	b.Run("Sequential", func(b *testing.B) {
		for b.Loop() {
			maximum(data)
		}
	})
	b.Run("Parallel", func(b *testing.B) {
		for b.Loop() {
			maxChunks(data)
		}
	})
}
