package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strconv"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 2 {
		inp := args[0]
		out := args[1]
		if inp[len(inp)-4:] != ".txt" || (out[len(out)-4:]) != ".txt" {
			fmt.Println("Please add two text files")
			return
		} else {

		}
	}
}

// Gestion des convertions de majuscule, minuscule, titre
func convertword(s string) {
	file, _ := ioutil.ReadFile(s)
	var tab []string
	var str string
	var str1 string
	//n est l'index de l'instance
	n := 0
	//x est le nombre de mot a modifié
	x := 0
	content := string(file)
	for i := 0; i < len(content); i++ {
		if str != "" {
			tab = append(tab, str)
			str = ""
		}
		if string(content[i]) == "(" {
			for string(content[i]) != ")" {
				str += string(content[i])
				i++
			}
		}
		str += string(content[i])
		if i == len(content)-1 && str != "" {
			tab = append(tab, str)
		}
	}
	for i := 0; i < len(tab); i++ {
		if string(tab[i][0]) == "(" {
			n = i
		}
	}

	for i, word := range tab[n] {
		if i > 0 && i < len(tab[n])-1 {
			if !isNum(string(word)) && word != ',' && word != ' ' {
				str1 += string(word)
			}
			if isNum(string(word)) {
				x, _ = strconv.Atoi(string(word))
			}
		}
	}
	if str1 == "up" {
		if x != 0 {
			for i := len(tab[n]) - x; i < len(tab[n]); i++ {
				tab[i] = strings.ToUpper(tab[i])
			}
		} else {
			tab[n-1] = strings.ToUpper(tab[n-1])
		}
	} else if str1 == "low" {
		if x != 0 {
			for i := len(tab[n]) - x; i < len(tab[n]); i++ {
				tab[i] = strings.ToLower(tab[i])
			}
		} else {
			tab[n-1] = strings.ToLower(tab[n-1])
		}
	} else if str1 == "cap" {
		if x != 0 {
			for i := len(tab[n]) - x; i < len(tab[n]); i++ {
				tab[i] = strings.ToTitle(tab[i])
			}
		} else {
			tab[n-1] = strings.ToTitle(tab[n-1])
		}
	}
}

func isNum(s string) bool {
	_, err := strconv.Atoi(s)
	if err != nil {
		return false
	}
	return true
}

func casewords(s string)

func convertbase(s string) {

}

func punctuation(s string) {

}

func vowel(s string) {

}
