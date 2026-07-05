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
	if size < 0 {
		return []int{}
	}
	randomSlice := make([]int, size)
	for i := range randomSlice {
		randomSlice[i] = rand.Int()
	}
	return randomSlice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	var maxInt = 0
	for _, v := range data {
		maxInt = max(maxInt, v)
	}
	return maxInt
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var wg sync.WaitGroup
	var mu sync.Mutex

	sliceLength := (len(data) / CHUNKS) + 1
	var maximums []int
	var chunkSlice []int

	for i := 0; i < CHUNKS; i++ {
		startSlice := i * sliceLength

		switch {
		case len(data) < startSlice+sliceLength:
			chunkSlice = data[startSlice:]
		default:
			chunkSlice = data[startSlice : startSlice+sliceLength]
		}

		wg.Add(1)
		go func(slice []int) {
			defer wg.Done()

			max := maximum(slice)

			mu.Lock()
			defer mu.Unlock()

			maximums = append(maximums, max)
		}(chunkSlice)
	}

	wg.Wait()
	max := maximum(maximums)
	return max
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	slice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(slice)
	end := time.Now()
	elapsed := end.Sub(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(slice)
	end = time.Now()
	elapsed = end.Sub(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
