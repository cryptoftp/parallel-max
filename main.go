package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements заполняет слайс положительными случайными числами.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for i := range data {
		data[i] = rand.Intn(math.MaxInt) + 1
	}
	return data
}

// maximum возвращает наибольшее число или 0 для пустого слайса.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, value := range data[1:] {
		if value > maxValue {
			maxValue = value
		}
	}
	return maxValue
}

// maxChunks параллельно ищет максимумы непустых частей слайса.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkCount := min(CHUNKS, len(data))
	chunkSize := len(data) / chunkCount
	remainder := len(data) % chunkCount
	maxima := make([]int, chunkCount)

	var wg sync.WaitGroup
	wg.Add(chunkCount)
	for i := 0; i < chunkCount; i++ {
		// Первые remainder частей получают по одному дополнительному элементу.
		start := i*chunkSize + min(i, remainder)
		end := start + chunkSize
		if i < remainder {
			end++
		}

		go func(index int, chunk []int) {
			defer wg.Done()
			maxima[index] = maximum(chunk)
		}(i, data[start:end])
	}

	wg.Wait()
	return maximum(maxima)
}

func main() {
	const resultFormat = "Максимальное значение элемента: %d\nВремя поиска: %d мкс\n"

	fmt.Printf("Генерируем %d положительных целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Последовательный поиск")
	start := time.Now()
	sequentialMax := maximum(data)
	sequentialTime := time.Since(start).Microseconds()
	fmt.Printf(resultFormat, sequentialMax, sequentialTime)

	fmt.Printf("Параллельный поиск в %d горутинах\n", CHUNKS)
	start = time.Now()
	parallelMax := maxChunks(data)
	parallelTime := time.Since(start).Microseconds()
	fmt.Printf(resultFormat, parallelMax, parallelTime)
}
