package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	elements := make([]int, size)

	for i := 0; i < size; i++ {
		elements[i] = rand.Intn(1_000_000) + 1 // Числа от 1 до 1_000_000
	}

	return elements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	// Слайс для хранения максимумов каждого чанка
	maxValues := make([]int, CHUNKS)

	var wg sync.WaitGroup

	// Размер каждого чанка
	chunkSize := len(data) / CHUNKS

	// Запускаем CHUNKS горутин
	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			// Вычисляем начальный и конечный индексы
			startIdx := index * chunkSize
			endIdx := startIdx + chunkSize

			// Для последнего чанка берём оставшиеся элементы
			if index == CHUNKS-1 {
				endIdx = len(data)
			}

			// Находим максимум в этом чанке
			chunk := data[startIdx:endIdx]
			maxValues[index] = maximum(chunk)
		}(i)
	}

	// Ждём завершения всех горутин
	wg.Wait()

	// Находим максимум среди максимумов
	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	elements := generateRandomElements(SIZE)
	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start1 := time.Now()
	max := maximum(elements)
	elapsed := time.Since(start1).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start2 := time.Now()
	max2 := maxChunks(elements)
	elapsed2 := time.Since(start2).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max2, elapsed2)
}
