// Susshruth Chandhra Gnan Pothula 251ADB006
// Resources used: Go math package docs (pkg.go.dev/math), Chatgpt Go AI chat link: https://chatgpt.com/share/6b21ca8f-88a0-83ed-b886-277ada061deb, https://go.dev/tour/moretypes/7, https://gobyexample.com/waitgroups, https://gobyexample.com/errors

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "SusshruthChandhraGnan"
	StudentSurname = "Pothula"
	StudentID      = "251ADB006"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// AI (ChatGPT Go): prompt "the assignment says chunkcount should return ceil(sqrt(n) but never fewer than 4. explain what ceil means here with a few examples." Link: https://chatgpt.com/share/6b21ca8f-88a0-83ed-b886-277ada061deb
	//   I used the explanation of rounding up with ceil.
	k := int(math.Ceil(math.Sqrt(float64(n))))
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// Website: https://go.dev/tour/moretypes/7
	//   I used it for taking sub-slices with nums[start:end].
	size := len(nums) / k
	extra := len(nums) % k // I give one more number to the first "extra" chunks
	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// AI (ChatGPT Go): prompt "I understand that both slices are already sorted but exactly can I combine them without sorting everything again? give an example" Link: https://chatgpt.com/share/6b21ca8f-88a0-83ed-b886-277ada061deb
	//   I used the idea of walking both slices with two indexes.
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
	// whatever is left in a or b is already sorted, so I just add it
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	// I merge neighbours in pairs each round, so the result doesn't keep getting copied
	for len(chunks) > 1 {
		var next [][]int
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i])
			}
		}
		chunks = next
	}
	return chunks[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// Website: https://gobyexample.com/waitgroups
	//   I used the WaitGroup pattern (Add, Done, Wait).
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

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// I copy nums first, because the chunks share memory with it
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)
	chunks := SplitChunks(numsCopy, ChunkCount(len(numsCopy)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// Website: https://gobyexample.com/errors
	//   I used it for returning an error with fmt.Errorf.
	var nums []int
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			// i starts at 0, but the first line is line 1
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
