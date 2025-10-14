package main

import "fmt"

func removeElement(nums []int, val int) int {
    array := []int{}
    for i := 0; i < len(nums); i++  {
        if nums[i] != val {
           array = append(array, nums[i])
        }
    }
    sum := len(array)
    return sum
}

func removeElement1(nums []int, val int) int {
    i := 0
    for j := 0; j < len(nums); j++ {
        if nums[j] != val {
            nums[i] = nums[j]
            i++
        }
    }
    return i
}

func main(){
	nums := []int{0,1,2,2,3,0,4,2}
	val := 2
	asc := removeElement(nums, val)
	fmt.Println(asc)
    asc2 := removeElement1(nums,val)
    fmt.Println(asc2)
}

// https://leetcode.com/problems/remove-element/?envType=problem-list-v2&envId=array