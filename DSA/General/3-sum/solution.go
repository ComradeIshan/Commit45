func threeSum(nums []int) [][]int {
	result := [][]int{}
	n := len(nums)
	sort.Ints(nums) //Sorts the original slice in ascending order.

	for i := 0; i < n -2; i ++{
		//skip duplicate value of i
		if i > 0 && nums[i]==nums[i-1] {
			continue
		}
		left := i + 1
		right := n - 1
		for left < right { //left<right to check and see for different indices
			sum := nums[i] + nums[left] + nums[right]
			if sum == 0 {
				result = append(result, []int{nums[i], nums[left], nums[right]})
				left ++
				right --

				for left < right && nums[left] == nums[left-1] {
					left ++
				}

				for left < right && nums[right] == nums[right+1] {
					right --
				}



			} else if sum < 0 {
				left++
			} else { //sum > 0
				right--
			}
		}
		
	}
	return result

}