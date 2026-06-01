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

func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	data := make([]int, size)
	for i := range data {
		data[i] = rand.Intn(size) + 1
	}
	return data
}

func maximum(data []int) (int, bool) {
	if len(data) == 0 {
		return 0, false
	}

	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max, true
}

func maxChunks(data []int) (int, bool) {
	if len(data) == 0 {
		return 0, false
	}

	chunkSize := len(data) / CHUNKS
	chunkMaxes := make([]int, CHUNKS)

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		start := i * chunkSize
		end := start + chunkSize

		// Last chunk takes any remaining elements.
		if i == CHUNKS-1 {
			end = len(data)
		}

		go func(idx int, chunk []int) {
			defer wg.Done()
			localMax := chunk[0]
			for _, v := range chunk[1:] {
				if v > localMax {
					localMax = v
				}
			}
			chunkMaxes[idx] = localMax
		}(i, data[start:end])
	}

	wg.Wait()

	result, ok := maximum(chunkMaxes)
	return result, ok
}

func main() {
	fmt.Printf("Генерируем %d целых чисел...\n", SIZE)
	data := generateRandomElements(SIZE)
	if data == nil {
		fmt.Println("Ошибка: не удалось сгенерировать данные")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток...")
	start := time.Now()
	singleMax, ok := maximum(data)
	elapsed := time.Since(start).Microseconds()
	if !ok {
		fmt.Println("Ошибка: слайс пуст")
		return
	}
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n\n", singleMax, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков...\n", CHUNKS)
	start = time.Now()
	chunksMax, ok := maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	if !ok {
		fmt.Println("Ошибка: слайс пуст")
		return
	}
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", chunksMax, elapsed)
}
