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
		return nil
	}

	values := make([]int, 0, size)
	for i := 1; i <= size; i++ {
		values = append(values, rand.Int())
	}
	return values

}

// maximum returns the maximum number of elements.
func maximum(data []int) int {

	if len(data) == 0 {
		return 0
	}

	if len(data) == 1 {
		return data[0]
	}
	maxValue := data[0]
	for _, v := range data[1:] {
		if v > maxValue {
			maxValue = v
		}
	}
	return maxValue

}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	sliceMax := make([]int, CHUNKS)
	var wg sync.WaitGroup

	if len(data) == 0 {
		return 0
	}

	if len(data) == 1 {
		return data[0]
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	sizePart := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		startIndex := i * sizePart        // индекс начала среза
		endIndex := startIndex + sizePart // индекс окончания среза
		if i == CHUNKS-1 {
			endIndex = len(data)
		}
		chunkSlice := data[startIndex:endIndex]

		wg.Add(1)
		go func(s []int) {
			defer wg.Done()
			maxValinChunk := maximum(s)
			sliceMax[i] = maxValinChunk

		}(chunkSlice)
	}
	wg.Wait()

	result := maximum(sliceMax)
	return result

}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	startSearch := time.Now()
	max := maximum(data)
	elapsed := time.Since(startSearch).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	startSearch = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(startSearch).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
