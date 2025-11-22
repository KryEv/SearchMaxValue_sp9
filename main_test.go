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

	type Data struct {
		in     []int
		out    int
		commit string
	}
	dataTest := []Data{
		{[]int{}, 0, "Ошибка при пустом слайсе"},
		{[]int{1}, 1, "Ошибка при одном элементе в слайсе"},
		{[]int{1, 5, 20, 50, 100}, 100, "Ошибка при слайс с несколькими элементами"},
		{[]int{-1, -5, -20, -50, -100, 10, 50, 100}, 100, "Ошибка при слайсе с отрицательными значениями"},
		{[]int{-1, -5, 100, 20, -50, 100}, 100, "Ошибка при слайсе с повторяющимися максимальными значениями"},
		{[]int{100, 10, 5, 50, 70}, 100, "Ошибка при проверки корректность обработки граничных значений. В начале"},
		{[]int{1, 10, 50, 100, 65}, 100, "Ошибка при проверки корректность обработки граничных значений. В середине"},
		{[]int{1, 10, 45, 88, 100}, 100, "Ошибка при проверки корректность обработки граничных значений. В конце"},
	}

	for _, d := range dataTest {
		max := maximum(d.in)
		assert.Equal(t, d.out, max, d.commit)
	}

}

// проверка функции поиска максимального значения в n-ое колличество потоков
func TestMaxChunks(t *testing.T) {

	type Data struct {
		in     []int
		out    int
		commit string
	}

	data := generateRandomElements(1000)
	maxOneStream := maximum(data)

	dataTest := []Data{
		{[]int{}, 0, "Ошибка при пустом слайсе"},
		{[]int{1}, 1, "Ошибка при одном элементе в слайсе"},
		{[]int{1, 5, 20, 50, 100}, 100, "Ошибка при слайс с несколькими элементами"},
		{[]int{-1, -5, -20, -50, -100, 10, 50, 100}, 100, "Ошибка при слайсе с отрицательными значениями"},
		{[]int{-1, -5, 100, 20, -50, 100}, 100, "Ошибка при слайсе с повторяющимися максимальными значениями"},
		{[]int{100, 10, 5, 50, 70}, 100, "Ошибка при проверки корректность обработки граничных значений. В начале"},
		{[]int{1, 10, 50, 100, 65}, 100, "Ошибка при проверки корректность обработки граничных значений. В середине"},
		{[]int{1, 10, 45, 88, 100}, 100, "Ошибка при проверки корректность обработки граничных значений. В конце"},
		{data, maxOneStream, "Ошибка при поиске максимально числа в слайсе из 1000 элементов"},
	}

	for _, d := range dataTest {
		max := maxChunks(d.in)
		assert.Equal(t, d.out, max, d.commit)
	}

}
