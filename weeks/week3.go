package weeks

import (
	"errors"
	"fmt"
)

func removeDuplicatesFromSliceWithMap(inputSlice []int) []int {
	fmt.Println(inputSlice)
	uniqueChecker := make(map[int]int)
	var resultSlice []int

	for _, v := range inputSlice {
		uniqueChecker[v]++
		if uniqueChecker[v] > 1 {
			continue
		}
		resultSlice = append(resultSlice, v)
	}
	fmt.Println(resultSlice)
	return resultSlice
}

func reverseSlice(inputSlice []int) []int {
	fmt.Println(inputSlice)
	sliceLen := len(inputSlice)
	resultSlice := make([]int, sliceLen)
	fmt.Println(resultSlice)

	for i := 0; i < sliceLen; i++ {
		resultSlice[i] = inputSlice[sliceLen-i-1]
	}
	fmt.Println(resultSlice)
	return resultSlice
}

func countSymbolFreqencyWithMap(text string) map[string]int {
	fmt.Println(text)
	stringBytesArr := []byte(text)
	resMap := make(map[string]int)
	for _, v := range stringBytesArr {
		resMap[string(v)]++
	}
	fmt.Println([]byte(" "))
	fmt.Println([]byte(" ")[0])
	delete(resMap, " ")
	fmt.Println(resMap)
	return resMap
}

func Subslice(s []int, start, end int) ([]int, error) {
	fmt.Println(s)
	if start >= end {
		return nil, errors.New("Start cannot be lower than End")
	}
	if end > len(s) {
		return nil, errors.New("End cannot be grater than Slice Length")
	}
	resultSlice := make([]int, 0, end-start)
	fmt.Println(resultSlice)
	resultSlice = append(resultSlice, s[start:end]...)
	fmt.Println(resultSlice)
	return resultSlice, nil
}
