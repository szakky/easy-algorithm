package search

// LinearSearch は numbers を先頭から順に調べ、target の位置と見つかったかどうかを返します。
// 見つからない場合は -1, false を返します。
func LinearSearch(numbers []int, target int) (int, bool) {
	for i := 0; i < len(numbers); i++ {
		number := numbers[i]
		if number == target {
			return i, true
		}
	}

	return -1, false
}
