package movezeros

import "fmt"

func MoveZeros(nums []int) {
	if len(nums) == 1 && nums[0] == 0 {
		return
	}

	// zeroCounter := 0
	for i := 1; i < len(nums); i++ {
		if nums[i-1] < nums[i] {
			// zeroCounter++
			j := i
			for j > 0 && nums[j] > nums[j-1] {
				j--
				nums[j] = nums[i]
			}
		}
		fmt.Println(nums)
	}
}