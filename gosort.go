// Senthury Vijayakumar 241ADB185
// Name: Senthury
// Surname: Vijayakumar
// Student ID: 241ADB185
// Resources used: ChatGPT (AI assistance).
// websites, or books used, following the course citation requirements.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces.
const (
	StudentName    = "Senthury"
	StudentSurname = "Vijayakumar"
	StudentID      = "241ADB185"
)

// ChunkCount returns ceil(sqrt(n)), but never fewer than 4.
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}

	count := int(math.Ceil(math.Sqrt(float64(n))))

	if count < 4 {
		return 4
	}

	return count
}

// SplitChunks splits nums into exactly k chunks.
// Larger chunks come first.
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	chunks := make([][]int, k)

	baseSize := len(nums) / k
	remainder := len(nums) % k

	start := 0

	for i := 0; i < k; i++ {
		size := baseSize

		if i < remainder {
			size++
		}

		end := start + size
		chunks[i] = append([]int{}, nums[start:end]...)
		start = end
	}

	return chunks
}

// MergeTwo merges two sorted slices into a new sorted slice.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))

	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// MergeAll merges any number of sorted chunks.
func MergeAll(chunks [][]int) []int {
	result := []int{}

	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
	}

	return result
}

// SortChunks sorts every chunk in its own goroutine
// and waits until all goroutines finish.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	if sortFn == nil {
		return
	}

	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

// ConcurrentSort sorts nums without modifying the original slice.
func ConcurrentSort(nums []int) []int {
	if len(nums) == 0 {
		return []int{}
	}

	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line.
// Blank lines are skipped. Invalid lines return an error
// containing the line number.
func ParseNumbers(text string) ([]int, error) {
	numbers := []int{}

	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid integer on line %d: %q",
				i+1,
				line,
			)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
