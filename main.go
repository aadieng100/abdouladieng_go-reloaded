package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	// args := os.Args[1:]
	// if len(args) == 2 {
	content := "1E (hex) files were added" // args[0]
	//out := args[1]
	//if inp[len(inp)-4:] != ".txt" || (out[len(out)-4:]) != ".txt" {
	// fmt.Println("Please add two text files")
	// return
	//} else {
	// Recuperation du texte dans le premier fichier texte
	//file, _ := ioutil.ReadFile(inp)
	//content := string(file)
	// Placement de tout les mots separer par un espace dans le tableau
	var tab []string
	var str string
	var str1 string
	// n est l'index de l'instance
	n := 0
	// x est le nombre de mot a modifié
	x := 0
	for i := 0; i < len(content); i++ {
		for string(content[i]) != " " && string(content[i]) != "(" {
			str += string(content[i])
			i++
		}
		if str != "" {
			tab = append(tab, str)
			str = ""
		}
		if string(content[i]) == "(" {
			for string(content[i]) != ")" {
				str += string(content[i])
				i++
			}
			str += ")"
		}
		if i == len(content)-1 && str != "" {
			tab = append(tab, str)
		}
	}
	for i := 0; i < len(tab); i++ {
		if string(tab[i][0]) == "(" {
			n = i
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
					for i := n - 1; i >= n-x; i-- {
						tab[i] = strings.ToUpper(tab[i])
						str1 = ""
					}
				} else {
					tab[n-1] = strings.ToUpper(tab[n-1])
					str1 = ""
				}
			} else if str1 == "low" {
				if x != 0 {
					for i := n - 1; i >= n-x; i-- {
						tab[i] = strings.ToLower(tab[i])
						str1 = ""
					}
				} else {
					tab[n-1] = strings.ToLower(tab[n-1])
					str1 = ""
				}
			} else if str1 == "cap" {
				if x != 0 {
					for i := n - 1; i >= n-x; i-- {
						tab[i] = strings.Title(tab[i])
						str1 = ""
					}
				} else {
					tab[n-1] = strings.Title(tab[n-1])
					str1 = ""
				}
			} else if str1 == "hex" {
				num := tab[n-1]
				dec, err := strconv.ParseInt(num, 16, 64)
				if err != nil {
					fmt.Println("Invalid number")
				}
				tab[n-1] = string(rune(dec))
			}
		}
	}
	// Gestion up low cap
}

//}
//}

// Gestion des convertions de majuscule, minuscule, titre

func isNum(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

// func casewords(s string)

// func convertbase(s string) {
// }

// func punctuation(s string) {
// }

// func vowel(s string) {
// }
