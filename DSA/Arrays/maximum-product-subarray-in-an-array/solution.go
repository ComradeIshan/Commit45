func maxProduct(nums []int) int {
	//your code goes here
	maxProduct := nums[0]
	currentMax:= nums[0]
	currentMin:= nums[0]
	for _, num := range nums[1:] { //nums[1:] this starts the iteration from the next element because we have already initilaze the first variable
		if num < 0 {
			currentMax, currentMin = currentMin, currentMax
		}	
	currentMax = max(currentMax * num, num)
    currentMin = min(currentMin * num , num)

    maxProduct = max(currentMax, maxProduct)

	}
	return maxProduct
}