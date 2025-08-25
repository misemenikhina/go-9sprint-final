package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {

	cases := []struct {
		size int
		want int
	}{
		{0, 0},
		{500, 500},
	}

	for _, v := range cases {
		received := generateRandomElements(v.size)
		assert.Equal(t, len(received), v.want)
	}
}

func TestMaximum(t *testing.T) {

	cases := []struct {
		values []int
		want   int
	}{
		{[]int{}, 0},
		{[]int{1}, 1},
		{[]int{1, 2, 3}, 3},
	}

	for _, v := range cases {
		received := maximum(v.values)
		assert.Equal(t, received, v.want)
	}

}

func TestMaxChunks(t *testing.T) {

	cases := []struct {
		values []int
		want   int
	}{
		{[]int{}, 0},        // пустой слайс
		{[]int{1}, 1},       // с одним элементом
		{[]int{1, 2, 3}, 3}, // меньше размера chunk
		{[]int{1, 2, 3, 10, 45, 12, 78, 87, 12, 11, 33, 45, 66}, 87}, // больше размера chunk

	}
	for _, v := range cases {
		received := maxChunks(v.values)
		assert.Equal(t, received, v.want)
	}
}
