package main

import "fmt"

func main() {
	var nums[4]int//declearing an array of size 4
	fmt.Println(len(nums))//length of array
	//element addition
	nums[0] = 10
	nums[1] = 20
	nums[2] = 30
	nums[3] = 40

	fmt.Println(nums)//printing entire array like java arraylist
	//int wale me default value 0
	//boolean me false
	//string empty string ""

	//declearing and initializing at the same time
	numbers := [5]int{1,2,3,4,5}
	fmt.Println(numbers)


	//2d arrays
	numi:=[2][2]int{{1,2},{3,4},}
	fmt.Println(numi)
}