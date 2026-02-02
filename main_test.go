package main

// Пишите тесты в этом файле
import (
	"testing"
)

// TestGenerateRandomElements тестирует функцию генерации данных
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{
			name:     "генерация нулевого размера",
			size:     0,
			expected: 0,
		},
		{
			name:     "генерация отрицательного размера",
			size:     -10,
			expected: 0,
		},
		{
			name:     "генерация одного элемента",
			size:     1,
			expected: 1,
		},
		{
			name:     "генерация 100 элементов",
			size:     100,
			expected: 100,
		},
		{
			name:     "генерация 1000 элементов",
			size:     1000,
			expected: 1000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			elements := generateRandomElements(tt.size)
			if len(elements) != tt.expected {
				t.Fatalf("ожидалась длина %d, получена %d", tt.expected, len(elements))
			}

			// Проверяем, что все элементы положительные
			for i, v := range elements {
				if v <= 0 {
					t.Fatalf("элемент с индексом %d не положительный: %d", i, v)
				}
			}
		})
	}
}

// TestMaximum тестирует функцию нахождения максимума
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		elements []int
		expected int
	}{
		{
			name:     "пустой слайс",
			elements: []int{},
			expected: 0,
		},
		{
			name:     "один элемент",
			elements: []int{5},
			expected: 5,
		},
		{
			name:     "два элемента, первый больше",
			elements: []int{10, 5},
			expected: 10,
		},
		{
			name:     "два элемента, второй больше",
			elements: []int{5, 10},
			expected: 10,
		},
		{
			name:     "три элемента, максимум в конце",
			elements: []int{1, 2, 3},
			expected: 3,
		},
		{
			name:     "три элемента, максимум в начале",
			elements: []int{10, 5, 3},
			expected: 10,
		},
		{
			name:     "три элемента, максимум в середине",
			elements: []int{5, 10, 3},
			expected: 10,
		},
		{
			name:     "все элементы одинаковые",
			elements: []int{7, 7, 7, 7},
			expected: 7,
		},
		{
			name:     "большой слайс",
			elements: []int{100, 50, 999, 1, 234, 5, 6},
			expected: 999,
		},
		{
			name:     "отрицательные числа",
			elements: []int{-5, -2, -10},
			expected: -2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.elements)
			if result != tt.expected {
				t.Fatalf("ожидалось %d, получено %d", tt.expected, result)
			}
		})
	}
}

// TestMaxChunks тестирует функцию нахождения максимума через чанки
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		elements []int
		expected int
	}{
		{
			name:     "пустой слайс",
			elements: []int{},
			expected: 0,
		},
		{
			name:     "один элемент",
			elements: []int{42},
			expected: 42,
		},
		{
			name:     "малый слайс",
			elements: []int{1, 5, 3, 9, 2},
			expected: 9,
		},
		{
			name:     "слайс размером CHUNKS",
			elements: []int{1, 2, 3, 4, 5, 6, 7, 8},
			expected: 8,
		},
		{
			name:     "слайс больше CHUNKS",
			elements: []int{10, 20, 30, 40, 50, 60, 70, 80, 100, 5},
			expected: 100,
		},
		{
			name:     "слайс с максимумом в разных позициях",
			elements: []int{100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
			expected: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.elements)
			if result != tt.expected {
				t.Fatalf("ожидалось %d, получено %d", tt.expected, result)
			}
		})
	}
}
