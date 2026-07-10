package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		inputValue    int
		expectedValue int
	}{
		{-1, 0},
		{0, 0},
		{100 * 100, 100 * 100},
	}
	for _, test := range tests {
		assert.Len(t, generateRandomElements(test.inputValue), test.expectedValue)
	}

}

func TestMaximum(t *testing.T) {
	tests := []struct {
		inputValue    []int
		expectedValue int
	}{
		{[]int{0, 1, 2, 3, 4, 5}, 5},
		{[]int{}, 0},
		{[]int{0, 0, 0, 0}, 0},
	}

	for _, test := range tests {
		assert.Equal(t, maximum(test.inputValue), test.expectedValue)
	}
}
