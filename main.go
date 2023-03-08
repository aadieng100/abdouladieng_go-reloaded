package main

import (
	"fmt"
	"io/ioutil"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 2 {
		inp := args[0]
		out := args[1]
		if inp[len(inp)-4:] != ".txt" || (out[len(out)-4:]) != ".txt" {
			fmt.Println("Please add two text files")
			return
		}
	}
}

func convertword(s string) {
	file,_ := ioutil.ReadFile(s)
	var tab []string 
	var tab1 []string
	var str string 
	var str1 string
	for i := 0; i < len(file); i++ {
		if string(file[i]) == "(" {
			j := i+1
			for string(file[j]) != ")" {
				str1 += string(file[j])
				j++
			}
		}else if string(file)
	}
}

func convertbase(s string) {

}

func punctuation(s string) {

}

func vowel(s string) {

}
