package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	assert.Len(t, generateRandomElements(-1), 0)
	assert.Len(t, generateRandomElements(0), 0)
	assert.Len(t, generateRandomElements(100*100), 100*100)
}

func TestMaximum(t *testing.T) {
	var testSliceFirst = []int{0, 1, 2, 3, 4, 5}
	var testSliceSecond = []int{}
	var testSliceThird = []int{0, 0, 0, 0}

	assert.Equal(t, maximum(testSliceFirst), 5)
	assert.Equal(t, maximum(testSliceSecond), 0)
	assert.Equal(t, maximum(testSliceThird), 0)
}
