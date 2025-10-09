package main

import (
	"fmt"
	"strings"
)

//https://leetcode.com/problems/longest-common-prefix/submissions/1796737059/?envType=problem-list-v2&envId=array


func longestCommonPrefix(strs []string) string {
  if len(strs) == 0{
        return ""
    }

	prefix := strs[0]
    for i := 0; i < len(strs); i++{
        for strings.Index(strs[i], prefix) != 0{
            prefix = prefix[:len(prefix)-1]
            if prefix == ""{
                return ""
            }
        }
        
    }

    return prefix
}

func main(){
    strs := []string {"flower","flower","flower"}
    fmt.Println(longestCommonPrefix(strs))
    strs2 := []string {"flor","flwer","flwe"}
    fmt.Println(longestCommonPrefix(strs2))
}