package datatypes

import (
	"fmt"
	"slices"
)

func ArraySliceExps() {
	var arr [10]int
	arr = [10]int{12, 34, 76, 48}

	arr[7] = 56 //cannot append but assign a value at index
	fmt.Println(arr)

	// For better options use slice with backing existing array
	var sli []int = []int{}
	sli = arr[0:]
	fmt.Println("array elements copied to slice ", sli)
	sli = []int{}

	//fmt.Println("accessing out of bounds indexes ", sli[20]) //causes out of bounds error

	base := []int{10, 20, 30, 40}
	a := base[1:3]                       // len=2, cap=3 (elements 20, 30; 40 is in spare capacity)
	b := append(a, []int{12, 20, 30}...) // reallocates new underlying array with len 5 and cap 6

	a[0] = 200 // this does not reflect on b becuase both have different underlying arrays
	fmt.Println(base, a, b, cap(a), len(b), cap(b))

	var newArr = []int{10, 20, 30, 40}
	fmt.Println("After removing element ", cloneAndRemoveIndex(newArr, 2), "original is ", newArr)
}

func cloneAndRemoveIndex(arr []int, index int) []int {
	newArr := slices.Clone(arr)
	return slices.Delete(newArr, index, index+1)
}
