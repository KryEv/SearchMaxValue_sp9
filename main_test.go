package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// проверка функции генерации данных
func TestGenerateRandomElements(t *testing.T) {

	// тест на нулевое значение размера слайса
	size := 0
	dataTest := generateRandomElements(size)
	assert.Equal(t, 0, len(dataTest), "Значение при нулевом размере слайса. 0 != %v", len(dataTest))

	// тест на отрицательное значение размера слайса
	size = -10
	dataTest = generateRandomElements(size)
	assert.Equal(t, 0, len(dataTest), "Значение при отрицательном размере слайса. 0 != %v", len(dataTest))

	// тест на проверку генерации случайных чисел
	size = 10_000
	dataTest1 := generateRandomElements(size)
	time.Sleep(1000 * time.Millisecond)
	dataTest2 := generateRandomElements(size)
	require.NotEqual(t, dataTest1, dataTest2, "Значения не случайны")

	// тест на проверку размера слайса
	sizeTest := []int{1, 5, 100, 1000, 10_000, 1_000_000}

	for i, size := range sizeTest {
		dataTest := generateRandomElements(size)

		if len(dataTest) != sizeTest[i] {
			assert.Equal(t, sizeTest[i], len(dataTest), "Ошибка при значении SIZE: %v", i)
		}
	}

}

// проверка функции поиска максимального значения в один поток
func TestMaximum(t *testing.T) {

	// проверка на пустой слайс
	data := []int{}
	max := maximum(data)
	assert.Equal(t, 0, max, "Ошибка при одном элементе в слайсе")

	// проверка на слайс с одним элементом
	data = []int{1}
	max = maximum(data)
	assert.Equal(t, data[0], max, "Ошибка при одном элементе в слайсе")

	// проверка на слайс с несколькими элементами
	data = []int{1, 5, 20, 50, 100}
	max = maximum(data)
	assert.Equal(t, 100, max, "Ошибка при слайс с несколькими элементами")

	// проверка на слайс с отрицательными числами
	data = []int{-1, -5, -20, -50, -100}
	max = maximum(data)
	assert.Equal(t, -1, max, "Ошибка при слайс с несколькими элементами")

	// проверка на слайс с повторяющимися максимальными значениями
	data = []int{-1, -5, 100, 20, -50, 100}
	max = maximum(data)
	assert.Equal(t, 100, max, "Ошибка при слайс с несколькими элементами")

	// проверка на корректность обработки граничных значений
	// в начале
	data = []int{100, 10, 5, 50, 70}
	max = maximum(data)
	assert.Equal(t, 100, max, "Ошибка при проверки корректность обработки граничных значений. В начале")

	// в середине
	data = []int{1, 10, 50, 100, 65}
	max = maximum(data)
	assert.Equal(t, 100, max, "Ошибка при проверки корректность обработки граничных значений. В середине")

	// в конце
	data = []int{1, 10, 45, 88, 100}
	max = maximum(data)
	assert.Equal(t, 100, max, "Ошибка при проверки корректность обработки граничных значений. В конце")
}

// проверка функции поиска максимального значения в n-ое колличество потоков
func TestMaxChunks(t *testing.T) {

	// проверка на пустой слайс
	Testdata := []int{}
	max := maxChunks(Testdata)
	assert.Equal(t, 0, max, "Значение при подаче на вход пустого слайса")

	// проверка на слайс с одним элементом
	Testdata = []int{10}
	max = maxChunks(Testdata)
	assert.Equal(t, 10, max, "Значение при подаче на вход слайса c одним значением")

	// проверка обработки данных при различном размере слайса и корректности результатов
	data := generateRandomElements(1000)

	// 5
	d := data[:5]
	maxOneStream := maximum(d)
	maxMultiStream := maxChunks(d)
	assert.Equal(t, maxOneStream, maxMultiStream, "Ошибка при поиске максимально числа в слайсе из 5 элементов")

	// 1000
	maxOneStream = maximum(data)
	maxMultiStream = maxChunks(data)
	assert.Equal(t, maxOneStream, maxMultiStream, "Ошибка при поиске максимально числа в слайсе из 1000 элементов")

}
