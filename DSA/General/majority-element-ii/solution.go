func majorityElementTwo(nums []int) []int {
	n := len(nums)
	cndn := n/3

	frequency := make(map[int]int) //same logic of the first problem as day 1
	result := []int{}

	for _,num := range nums {
		frequency[num] ++ //this is the no of times a number has appeared (count basically)
	}
	//now check for the condition in the frequency map.
	for num, count := range frequency{
		if count > cndn {
			result = append(result, num)
		}

	}
	return result
}