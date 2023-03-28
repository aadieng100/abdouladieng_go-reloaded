package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strconv"
	"strings"
)

func vSpliter(s string, c int) bool {
	test := []string{"(cap)", "(low)", "(bin)", "(hex)"}
	test1 := []string{"(cap, ", "(low, ", "(bin, ", "(hex, ", "(up, "}
	if c+5 < len(s) {
		for i := 0; i < len(test); i++ {
			if s[c:c+5] == test[i] {
				return true
			}
		}
		if s[c:c+5] == "(up, " {
			return true
		}
	}
	if c+6 < len(s) {
		for j := 0; j < len(test1); j++ {
			if s[c:c+6] == test1[j] {
				return true
			}
		}
	}
	if c+4 < len(s) {
		if s[c:c+4] == "(up)" {
			return true
		}
	}
	return false
}

func Spliter(content string) []string {
	var str string
	var tab []string
	for i := 0; i < len(content); i++ {
		for string(content[i]) != " " && string(content[i]) != "(" && string(content[i]) != "," && string(content[i]) != "." && string(content[i]) != "!" && string(content[i]) != "?" && string(content[i]) != ":" && string(content[i]) != ";" {
			str += string(content[i])
			if i+1 == len(content) {
				break
			}
			i++
		}
		if str != "" {
			tab = append(tab, str)
			str = ""
		}
		if string(content[i]) == "," || string(content[i]) == "." || string(content[i]) == "!" || string(content[i]) == "?" || string(content[i]) == ":" || string(content[i]) == ";" {
			tab = append(tab, string(content[i]))
		}
		// Je met dans le tableau comme suit [..., "(cap, 10)", "'I am xander'", ...]
		if string(content[i]) == "(" {
			c := i
			if vSpliter(content, c) {
				for string(content[i]) != ")" {
					if i == len(content)-1 && string(content[i]) != ")" {
						fmt.Println("Parentheses must be closed.")
						os.Exit(0)
					} else if string(content[i]) == "(" && i != c {
						fmt.Println("Parentheses must be closed before open an other.")
						os.Exit(0)
					}
					str += string(content[i])
					i++
				}
				str += ")"
				tab = append(tab, str)
				str = ""
			} else {
				str += string(content[i])
			}
		}
		if i == len(content)-1 && str != "" {
			tab = append(tab, str)
		}
	}
	return tab
}

func vInstance(s string) bool {
	test := []string{"(cap)", "(low)", "(bin)", "(hex)", "(up)"}
	for _, word := range test {
		if s == word {
			return true
		}
	}
	return false
}

func Instance(tab []string) []string {
	var str1 string
	// b := 0
	// n est l'index de l'instance
	n := 0
	// x est le nombre de mot a modifié
	x := 0
	for i := 0; i < len(tab); i++ {
		if i > 0 && string(tab[i][0]) == "(" {
			n = i
			a := tab[n]
			m := ""
			for i := 0; i < len(a)-1; i++ {
				if i > 0 && i < len(a)-1 {
					if !isNum(string(a[i])) && a[i] != ',' && a[i] != ' ' && a[i] != ';' && a[i] != '!' && a[i] != '?' && a[i] != '\'' {
						str1 += string(a[i])
					}
					if isNum(string(a[i])) {
						for i < len(a)-1 {
							if !isNum(string(a[i])) {
								fmt.Println("Please make number only number in instance.")
								os.Exit(0)
							}
							m += string(a[i])
							i++
						}
						x, _ = strconv.Atoi(m)
						if x == 0 {
							fmt.Println("Please enter a number superior than 0 in instances.")
							os.Exit(0)
						}
					}
					if i == len(a)-2 && (str1 != "up" && str1 != "cap" && str1 != "low" && str1 != "bin" && str1 != "hex") {
						str1 = ""
					}
				}
			}
			if a[len(a)-(len(m)+2)] == '-' {
				fmt.Println("Number in instance can't be negative.")
				os.Exit(0)
			}
			if len(tab[i]) > 5 && (string(tab[i][:4]) == "(bin" || string(tab[i][:4]) == "(hex") {
				fmt.Println("Only (up), (low), (cap) can take <number>.")
				os.Exit(0)
			}
			// Gestion instances
			if n >= x && tab[n] != tab[0] {
				if str1 == "up" {
					if x != 0 {
						for i := n - 1; i >= n-x; i-- {
							if !vInstance(tab[i]) {
								tab[i] = strings.ToUpper(tab[i])
							}
						}
						tab[n] = ""
						str1 = ""
					} else {
						if !vInstance(tab[n-1]) {
							tab[n-1] = strings.ToUpper(tab[n-1])
						}
						str1 = ""
						tab[n] = ""
					}
					x = 0
					i -= 1
				} else if str1 == "low" {
					if x != 0 {
						for i := n - 1; i >= n-x; i-- {
							if !vInstance(tab[i]) {
								tab[i] = strings.ToLower(tab[i])
								tab[n] = ""
							}
						}
						str1 = ""
					} else {
						if !vInstance(tab[n-1]) {
							tab[n-1] = strings.ToLower(tab[n-1])
						}
						str1 = ""
						tab[n] = ""
					}
					x = 0
					i -= 1
				} else if str1 == "cap" {
					if x != 0 {
						for i := n - 1; i >= n-x; i-- {
							if !vInstance(tab[i]) {
								tab[i] = strings.ToLower(tab[i])
								tab[i] = strings.Title(tab[i])
							}
							str1 = ""
							tab[n] = ""
						}
					} else {
						if !vInstance(tab[n-1]) {
							tab[n-1] = strings.ToLower(tab[n-1])
							tab[n-1] = strings.Title(tab[n-1])
						}
						str1 = ""
						tab[n] = ""
					}
					x = 0
					i -= 1
				} else if str1 == "hex" {
					num := tab[n-1]
					dec, err := strconv.ParseInt(num, 16, 64)
					if err != nil {
						fmt.Println("The caractere cannot be convert to decimal.")
						os.Exit(0)
					}
					tab[n-1] = strconv.Itoa(int(dec))
					str1 = ""
					tab[n] = ""
					i -= 1
				} else if str1 == "bin" {
					num := tab[n-1]
					dec, err := strconv.ParseInt(num, 2, 64)
					if err != nil {
						fmt.Println("The caractere cannot be convert to decimal.")
						os.Exit(0)
					}
					tab[n-1] = strconv.Itoa(int(dec))
					str1 = ""
					tab[n] = ""
					i -= 1
				}
				tab = wash(tab)
			} else {
				fmt.Println("Number of words to modify is superior than number of word.")
				os.Exit(0)
			}
		}
	}
	return tab
}

func DelInstance(tab []string) []string {
	var tab1 []string
	for i, word := range tab {
		if (len(tab[i]) > 4 && len(tab[i]) <= 9) && (string(tab[i][:5]) == "(cap)" || string(tab[i][:5]) == "(low)" || string(tab[i][:5]) == "(hex)" || string(tab[i][:5]) == "(bin)") {
			tab[i] = ""
		} else if (len(tab[i]) > 4 && len(tab[i]) <= 9) && (string(tab[i][:5]) == "(cap," || string(tab[i][:5]) == "(low," || string(tab[i][:3]) == "(up") {
			tab[i] = ""
		} else if len(tab[i]) >= 4 && (string(tab[i][:4]) == "(up)" || string(tab[i][:4]) == "(up,") {
			tab[i] = ""
		} else {
			tab1 = append(tab1, word)
		}
	}
	return tab1
}

func Ponct(tab1 []string) []string {
	var tmp []string
	for i := 0; i < len(tab1); i++ {
		if i > 0 && (tab1[i] == "," || tab1[i] == "." || tab1[i] == "!" || tab1[i] == "?" || tab1[i] == ":" || tab1[i] == ";") {
			tab1[i-1] = tab1[i-1] + tab1[i]
			tab1[i] = ""
		}
		if i > 0 && tab1[i] == "!?" {
			tab1[i-1] = tab1[i-1] + tab1[i]
		}
	}
	for i := 1; i < len(tab1); i++ {
		if string(tab1[i]) == "." && string(tab1[i-1][len(tab1[i-1])-1]) == "." {
			tab1[i-1] = tab1[i-1] + tab1[i]
			tab1[i] = ""
			i -= 1
		}
		tab1 = wash(tab1)
	}
	tab1 = wash(tab1)
	for i := 0; i < len(tab1); i++ {
		if len(tab1[i]) > 1 && (string(tab1[i][0]) == "." || string(tab1[i][0]) == "," || string(tab1[i][0]) == "!" || string(tab1[i][0]) == "?" || string(tab1[i][0]) == ":" || string(tab1[i][0]) == ";") {
			if i > 0 && i != len(tab1)-1 && string(tab1[i][1]) != "." {
				tab1[i-1] = tab1[i-1] + string(tab1[i][0])
				tab1[i] = tab1[i][1:]
			} else {
				if i > 0 {
					tab1[i-1] = tab1[i-1] + string(tab1[i])
					tab1 = tab1[:len(tab1)-1]
				}
			}
		}
	}
	for i := 0; i < len(tab1); i++ {
		if i > 0 && (string(tab1[i]) == "..." || string(tab1[i]) == "?!") {
			tab1[i-1] = tab1[i-1] + string(tab1[i])
			tab1[i] = ""
		}
		if tab1[i] != "" {
			tmp = append(tmp, tab1[i])
		}
	}
	tab1 = nil
	tab1 = tmp
	tmp = nil
	return tab1
}

func Vide(tab []string) bool {
	for _, word := range tab {
		if word == "" {
			return true
		}
	}
	return false
}

func wash(tab []string) []string {
	tmp := []string{}
	for _, word := range tab {
		if word != "" {
			tmp = append(tmp, word)
		}
	}
	return tmp
}

func carGrif(tab1 []string) []string {
	tab := []string{}
	str := ""
	str1 := ""
	str = strings.Join(tab1, " ")
	for i := 0; i < len(str); i++ {
		if i > 0 && i+1 < len(str) {
			if string(str[i]) == "'" && (rune(str[i-1]) >= 'a' && rune(str[i-1]) <= 'z') && (rune(str[i+1]) >= 'a' && rune(str[i+1]) <= 'z') {
				str1 += string(str[i])
				continue
			} else if string(str[i]) == "'" && (rune(str[i-1]) < 'a' && rune(str[i-1]) > 'z') || (rune(str[i+1]) < 'a' && rune(str[i+1]) > 'z') {
				str1 += " ' "
				continue
			}
		}
		if string(str[i]) == "'" {
			str1 += " ' "
			continue
		}
		str1 += string(str[i])
	}
	tab = strings.Split(str1, " ")
	tab = wash(tab)
	return tab
}

func Griffe(tab1 []string) []string {
	count := 0
	tab1 = carGrif(tab1)
	for i := 0; i < len(tab1); i++ {
		if i+1 < len(tab1) && string(tab1[i]) == "'" && count == 0 {
			tab1[i+1] = "'" + tab1[i+1]
			tab1[i] = ""
			count = 1
		}
		if i > 0 && string(tab1[i]) == "'" && count == 1 {
			tab1[i-1] = tab1[i-1] + "'"
			tab1[i] = ""
			count = 0
		}
		if string(tab1[i]) == "''" {
			count = 0
		}
		if Vide(tab1) {
			tab1 = wash(tab1)
			i -= 1
		}
	}
	tab1 = wash(tab1)
	tab1 = Ponct(tab1)
	return tab1
}

func Vowel(tab1 []string) []string {
	for i := 0; i < len(tab1)-1; i++ {
		if len(tab1) > 1 {
			if tab1[i] == "a" && (string(tab1[i+1][0]) == "a" || string(tab1[i+1][0]) == "e" || string(tab1[i+1][0]) == "i" || string(tab1[i+1][0]) == "o" || string(tab1[i+1][0]) == "u" || string(tab1[i+1][0]) == "h") {
				tab1[i] = "an"
			}
			if tab1[i] == "a" && (string(tab1[i+1][0]) == "A" || string(tab1[i+1][0]) == "E" || string(tab1[i+1][0]) == "I" || string(tab1[i+1][0]) == "O" || string(tab1[i+1][0]) == "U" || string(tab1[i+1][0]) == "H") {
				tab1[i] = "an"
			}
			if tab1[i] == "A" && (string(tab1[i+1][0]) == "a" || string(tab1[i+1][0]) == "e" || string(tab1[i+1][0]) == "i" || string(tab1[i+1][0]) == "o" || string(tab1[i+1][0]) == "u" || string(tab1[i+1][0]) == "h") {
				tab1[i] = "An"
			}
			if tab1[i] == "A" && (string(tab1[i+1][0]) == "A" || string(tab1[i+1][0]) == "E" || string(tab1[i+1][0]) == "I" || string(tab1[i+1][0]) == "O" || string(tab1[i+1][0]) == "U" || string(tab1[i+1][0]) == "H") {
				tab1[i] = "AN"
			}
		}
	}
	return tab1
}

func Result(out string, tab1 []string) {
	result := strings.Join(tab1, " ") + "\n"
	f, err := os.Create(out)
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()
	_, err2 := f.WriteString(result)

	if err2 != nil {
		log.Fatal(err2)
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 2 {
		inp := args[0]
		out := args[1]
		if len(inp) < 5 || len(out) < 5 || inp[len(inp)-4:] != ".txt" || (out[len(out)-4:]) != ".txt" {
			fmt.Println("Please add two text files")
			return
		} else {
			// Recuperation du texte dans le premier fichier texte
			file, _ := ioutil.ReadFile(inp)
			content := string(file)
			// Placement de tout les mots separer par un espace dans le tableau
			var tab []string
			var tab1 []string
			tab = Spliter(content)
			// Gestion instance
			tab = Instance(tab)
			// Suppression Instance
			tab1 = DelInstance(tab)
			// Gestion Ponctuation
			tab1 = Ponct(tab1)
			// Gestion "'"
			tab1 = Griffe(tab1)
			tab1 = Griffe(tab1)
			// Gestion Voyelles
			tab1 = Vowel(tab1)
			// Gestion Resultat
			Result(out, tab1)
		}
	} else {
		fmt.Println("Please add two text files")
	}
}

func isNum(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}
