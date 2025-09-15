package main

func IsSorted(f func(a, b int) int, arr []int) bool {
	ascending := true
	descending := true

	for i := 0; i < len(arr)-1; i++ {
		if f(arr[i], arr[i+1]) > 0 {
			ascending = false
		}
		if f(arr[i], arr[i+1]) < 0 {
			descending = false
		}
	}

	return ascending || descending
}
