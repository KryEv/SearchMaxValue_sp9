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
	r := rand.New(src)

	for i := 0; i < size; i++ {
		randomNumber := r.Int()
		sliceRandomNumber = append(sliceRandomNumber, randomNumber)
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

	var sizeSlise, sliceBegin, sliceEnd, max int
	var slice []int
	sliceMax := make([]int, CHUNKS)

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
		return maximum(data)
	}

	// размер среза
	sizeSlise = len(data) / CHUNKS

	// создаем горунтины
	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		//  начальный индекс среза
		sliceBegin = i * sizeSlise

		// конечный индекс среза
		if i == CHUNKS-1 {
			slice = data[sliceBegin:] // конечный индекс среза, когда размер слайса не кратен CHUNKS
		} else {
			sliceEnd = sliceBegin + sizeSlise
			slice = data[sliceBegin:sliceEnd]
		}

		go func(slice []int, i int) {
			// уменьшаем счётчик, когда горутина завершает работу
			defer wg.Done()

			// слайс с одним элементом
			if len(slice) == 1 {
				sliceMax[i] = slice[0]
				return
			}

			max = slice[0]

			// перебираем слайс
			for _, d := range slice {
				if max < d {
					max = d
				}
			}

			sliceMax[i] = max

		}(slice, i)
	}
	// ждём завершения всех горутин
	wg.Wait()

	// проверяем что все горунтины вернули свои значения
	if len(sliceMax) != CHUNKS {
		return 0
	}

	return maximum(sliceMax)
}

func main() {

	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	// один поток
	mas := generateRandomElements(SIZE)

	fmt.Printf("\nИщем максимальное значение в один поток\n")

	start := time.Now()
	max := maximum(mas)
	elapsed := time.Since(start).Microseconds()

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
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
