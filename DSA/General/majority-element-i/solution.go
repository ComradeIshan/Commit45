func majorityElement(nums []int) int {
	// n := len(nums)
	// for _, num := range nums {
	// 	count := 0
	// 	for _, other := range nums {
	// 		if num == other {
	// 			count = count +1
	// 		}
	// 	}
	// 	if count > n/2 {
	// 		return num
	// 	}
	// }
	// return -1
	frequency := make(map[int]int)
	n := len(nums)
	for _, num := range nums {
		frequency[num]++
		if frequency[num] > n/2 {
			return num
		}
	}
	return -1
}