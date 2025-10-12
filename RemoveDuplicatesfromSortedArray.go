package main

import "fmt"

func removeDuplicates(nums []int) ([]int, int) {
	array := []int{}
	for i := 0 ; i < len(nums); i++ {
		exist := false
		for j := 0 ; j < len(array); j++{
			if nums[i] == j {
				exist = true
				break
			}
		}
			if !exist{
				array =  append(array, nums[i])
			}	
	}
	count := len(nums) - len(array)
	for i:=0;i<count;i++  {
		array = append(array, 0)
	}
	
	return array, count
}

func main() {
	nums := []int{0,0,1,1,1,2,2,3,3,4}
	result, count := removeDuplicates(nums)
	fmt.Println(result , count)
}

// https://leetcode.com/problems/remove-duplicates-from-sorted-array/submissions/1799506922/?envType=problem-list-v2&envId=array