func sortZeroOneTwo(nums []int) {
	count0, count1, count2 := 0, 0, 0
	for _, num := range nums {
		if num == 0 {
			count0++
		} else if num == 1 {
			count1++
		} else if num == 2 {
			count2++
		}
		//now we just have to overwrite the array
		index := 0
		for i := 0; i < count0; i++{
			nums[index] = 0
			index ++
		}
		for i := 0; i < count1; i++{
			nums[index] = 1
			index ++
		}
		for i := 0; i < count2; i++{
			nums[index] = 2
			index ++
		}
	}
}