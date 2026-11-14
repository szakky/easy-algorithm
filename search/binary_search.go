package search

func BinarySearch(numbers []int, target int) (int, bool){
	left := 0
	right := len(numbers)-1

	for left <= right{
		mid := left + (right-left)/2
		if numbers[mid] == target{
			return mid, true
		}else if numbers[mid] > target{
			right = mid-1
		}else{
			left = mid+1
		}
	}
	return -1, false
}