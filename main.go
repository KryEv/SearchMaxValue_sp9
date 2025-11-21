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

	var sliceRandomNumber []int

	// проверка входных данных
	if size <= 0 {
		return sliceRandomNumber
	}
	// генерация рандомных чисел
	src := rand.NewSource(time.Now().Unix())

	for i := 0; i < size; i++ {
		randomNumber := src.Int63()
		sliceRandomNumber = append(sliceRandomNumber, int(randomNumber))
	}

	return sliceRandomNumber

}

// maximum returns the maximum number of elements.
func maximum(data []int) int {

	var max int

	// когда слайс пустой
	if len(data) == 0 {
		return 0
	}
	// слайс с одним элементом
	if len(data) == 1 {
		return data[0]
	}
	// принимаем первое значение за максимальное
	max = data[0]
	// перебираем слайс
	for _, d := range data {
		if max < d {
			max = d
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	var wg sync.WaitGroup
	var mu sync.Mutex

	var sizeSlise, sliceBegin, sliceEnd, streams, max int
	var sliceMaxGorun, slice []int

	// когда слайс пустой
	if len(data) == 0 {
		return 0
	}
	// слайс с одним элементом
	if len(data) == 1 {
		return data[0]
	}
	// устанавливаем количество горунти в зависимость от исходных данных
	if len(data) < CHUNKS {
		streams = len(data)
	} else {
		streams = CHUNKS
	}

	// размер среза
	sizeSlise = len(data) / streams

	// создаем горунтины
	for i := 0; i < streams; i++ {
		wg.Add(1)

		//  начальный индекс среза
		sliceBegin = i * sizeSlise

		// конечный индекс среза
		if i == streams-1 {
			slice = data[sliceBegin:] // конечный индекс среза, когда размер слайса не кратен streams
		} else {
			sliceEnd = sliceBegin + sizeSlise
			slice = data[sliceBegin:sliceEnd]
		}

		go func(slice []int) {
			// уменьшаем счётчик, когда горутина завершает работу
			defer wg.Done()

			// слайс с одним элементом
			if len(slice) == 1 {
				mu.Lock()
				sliceMaxGorun = append(sliceMaxGorun, slice[0])
				mu.Unlock()
				return
			}

			max = slice[0]

			// перебираем слайс
			for _, d := range slice {
				if max < d {
					max = d
				}
			}
			mu.Lock()
			sliceMaxGorun = append(sliceMaxGorun, max)
			mu.Unlock()

		}(slice)
	}
	// ждём завершения всех горутин
	wg.Wait()

	// проверяем что все горунтины вернули свои значения
	if len(sliceMaxGorun) != streams {
		return 0
	}

	return maximum(sliceMaxGorun)
}

func main() {

	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	// один поток
	mas := generateRandomElements(SIZE)

	fmt.Printf("\nИщем максимальное значение в один поток\n")

	start := time.Now()
	max := maximum(mas)
	end := time.Now()
	elapsed := end.Sub(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	// многопоточная работа
	var stream int

	if SIZE < CHUNKS {
		stream = SIZE
	} else {
		stream = CHUNKS
	}

	fmt.Printf("\nИщем максимальное значение в %d потоков\n", stream)

	start = time.Now()
	max = maxChunks(mas)
	end = time.Now()
	elapsed = end.Sub(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
