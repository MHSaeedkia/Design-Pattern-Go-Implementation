package main

import "fmt"

type SortStrategy interface {
	Sort(unsorted []int) (sorted []int)
}

type BubbleSortStrategy struct{}

func NewBubbleSortStrategy() SortStrategy {
	return &BubbleSortStrategy{}
}

func (bss *BubbleSortStrategy) Sort(unsorted []int) (sorted []int) {
	fmt.Println("Bubble sort implementation")
	return unsorted
}

type QuickSortStrategy struct{}

func NewQuickSortStrategy() SortStrategy {
	return &QuickSortStrategy{}
}

func (qss *QuickSortStrategy) Sort(unsorted []int) (sorted []int) {
	fmt.Println("Quick sort implementation")
	return unsorted
}

type Sorter struct {
	sorter SortStrategy
}

func NewSorter(sorter SortStrategy) *Sorter {
	return &Sorter{sorter}
}

func (s *Sorter) Sort(unsorted []int) (sorted []int) {
	return s.sorter.Sort(unsorted)
}

func main() {
	fmt.Println("Hello Strategy Pattern")

	unsort := []int{1, 10, 3, 5, 2}
	bubbleSort := NewBubbleSortStrategy()
	quickSort := NewQuickSortStrategy()

	sorter1 := NewSorter(bubbleSort)
	_ = sorter1.Sort(unsort)

	sorter2 := NewSorter(quickSort)
	_ = sorter2.Sort(unsort)
}
