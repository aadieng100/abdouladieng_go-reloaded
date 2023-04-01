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
	test1 := []string{"(cap, ", "(low, ", "(up, "}
	if c+5 <= len(s) {
		for i := 0; i < len(test); i++ {
			if s[c:c+5] == test[i] {
				return true
			}
		}
		if s[c:c+5] == "(up, " {
			return true
		}
	}
	if c+6 <= len(s) {
		for j := 0; j < len(test1); j++ {
			if s[c:c+6] == test1[j] {
				return true
			}
		}
	}
	if c+4 <= len(s) {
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
		// Je met dans le tableau comme suit [..., "(cap, 10)", ...]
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

func gInstance(tab []string, i int) []string {
	if tab[i] == "(up)" {
		tab[i-1] = strings.ToUpper(tab[i-1])
		tab[i] = ""
		if i+1 < len(tab) && tab[i+1] == ")" {
			tab[i-1] = tab[i-1] + ")"
			tab[i+1] = ""
		}
	} else if tab[i] == "(cap)" {
		tab[i-1] = strings.ToLower(tab[i-1])
		tab[i-1] = strings.Title(tab[i-1])
		tab[i] = ""
		if i+1 < len(tab) && tab[i+1] == ")" {
			tab[i-1] = tab[i-1] + ")"
			tab[i+1] = ""
		}
	} else if tab[i] == "(low)" {
		tab[i-1] = strings.ToLower(tab[i-1])
		tab[i] = ""
		if i+1 < len(tab) && tab[i+1] == ")" {
			tab[i-1] = tab[i-1] + ")"
			tab[i+1] = ""
		}
	} else if tab[i] == "(bin)" {
		num := tab[i-1]
		dec, err := strconv.ParseInt(num, 2, 64)
		if err != nil {
			fmt.Println("The caractere cannot be convert to decimal.")
			os.Exit(0)
		}
		tab[i-1] = strconv.Itoa(int(dec))
		tab[i] = ""
		if i+1 < len(tab) && tab[i+1] == ")" {
			tab[i-1] = tab[i-1] + ")"
			tab[i+1] = ""
		}
	} else if tab[i] == "(hex)" {
		num := tab[i-1]
		dec, err := strconv.ParseInt(num, 16, 64)
		if err != nil {
			fmt.Println("The caractere cannot be convert to decimal.")
			os.Exit(0)
		}
		tab[i-1] = strconv.Itoa(int(dec))
		tab[i] = ""
		if i+1 < len(tab) && tab[i+1] == ")" {
			tab[i-1] = tab[i-1] + ")"
			tab[i+1] = ""
		}
	}
	tab = wash(tab)
	return tab
}

func gInstanceNum(tab []string, i int) []string {
	s := tab[i]
	j := 6
	ins := i
	str := ""
	if s[:6] == "(cap, " {
		for string(s[j]) != ")" {
			str += string(s[j])
			j++
		}
		n, err := strconv.Atoi(str)
		if err != nil {
			return tab
		} else if n > 0 && n <= i {
			for k := n; k > 0; k-- {
				tab[i-1] = strings.ToLower(tab[i-1])
				tab[i-1] = strings.Title(tab[i-1])
				i--
			}
			tab[ins] = ""
			if ins+1 < len(tab) && tab[ins+1] == ")" {
				tab[ins-1] = tab[ins-1] + ")"
				tab[ins+1] = ""
			}
		} else if n > i {
			fmt.Println("Number of words to modify is superior than number of word.")
			os.Exit(0)
		}
	} else if s[:6] == "(low, " {
		for string(s[j]) != ")" {
			str += string(s[j])
			j++
		}
		n, err := strconv.Atoi(str)
		if err != nil {
			return tab
		} else if n > 0 && n <= i {
			for k := n; k > 0; k-- {
				tab[i-1] = strings.ToLower(tab[i-1])
				i--
			}
			tab[ins] = ""
			if ins+1 < len(tab) && tab[ins+1] == ")" {
				tab[ins-1] = tab[ins-1] + ")"
				tab[ins+1] = ""
			}
		} else if n > i {
			fmt.Println("Number of words to modify is superior than number of word.")
			os.Exit(0)
		}
	} else {
		j = 5
		for string(s[j]) != ")" {
			str += string(s[j])
			j++
		}
		n, err := strconv.Atoi(str)
		if err != nil {
			return tab
		} else if n > 0 && n <= i {
			for k := n; k > 0; k-- {
				tab[i-1] = strings.ToUpper(tab[i-1])
				i--
			}
			tab[ins] = ""
			if ins+1 < len(tab) && tab[ins+1] == ")" {
				tab[ins-1] = tab[ins-1] + ")"
				tab[ins+1] = ""
			}
		} else if n > i {
			fmt.Println("Number of words to modify is superior than number of word.")
			os.Exit(0)
		}
	}
	tab = wash(tab)
	return tab
}

func Instance(tab []string) []string {
	for i := 0; i < len(tab); i++ {
		l := len(tab)
		if i > 0 && vSpliter(tab[i], 0) && vInstance(tab[i]) {
			tab = gInstance(tab, i)
			if l != len(tab) {
				i--
			}
			continue
		}
		if i > 0 && vSpliter(tab[i], 0) && !vInstance(tab[i]) {
			tab = gInstanceNum(tab, i)
			if l != len(tab) {
				i--
			}
		}
	}
	return tab
}

func Ponct(tab1 []string) []string {
	tab := []string{}
	str := ""
	str1 := ""
	str = strings.Join(tab1, " ")
	for i := 0; i < len(str); i++ {
		if string(str[i]) == "." || string(str[i]) == "," || string(str[i]) == ";" || string(str[i]) == ":" || string(str[i]) == "!" || string(str[i]) == "?" {
			str1 += " " + string(str[i]) + " "
			continue
		}
		str1 += string(str[i])
	}
	tab = strings.Split(str1, " ")
	tab = wash(tab)
	for i := 0; i < len(tab); i++ {
		if i > 0 {
			if tab[i] == "." || tab[i] == "," || tab[i] == ";" || tab[i] == "!" || tab[i] == "?" || tab[i] == ":" {
				tab[i-1] = tab[i-1] + tab[i]
				tab[i] = ""
				tab = wash(tab)
				i -= 1
			}
		}
	}
	tab = wash(tab)
	return tab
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
	count := 0
	str = strings.Join(tab1, " ")
	for i := 0; i < len(str); i++ {
		if i > 0 && i+1 < len(str) {
			if string(str[i]) == "'" && ((rune(str[i-1]) >= 'a' && rune(str[i-1]) <= 'z') || (rune(str[i-1]) >= 'A' && rune(str[i-1]) <= 'Z') || (rune(str[i-1]) >= '1' && rune(str[i-1]) <= '9')) && ((rune(str[i+1]) >= 'a' && rune(str[i+1]) <= 'z') || (rune(str[i+1]) >= 'A' && rune(str[i+1]) <= 'Z') || (rune(str[i+1]) >= '0' && rune(str[i+1]) <= '9')) {
				str1 += string(str[i])
				continue
			} else if string(str[i]) == "'" && ((rune(str[i-1]) < 'a' && rune(str[i-1]) > 'z') && (rune(str[i-1]) < 'A' && rune(str[i-1]) > 'Z') && (rune(str[i-1]) < '0' && rune(str[i-1]) > '9')) || ((rune(str[i+1]) < 'a' && rune(str[i+1]) > 'z') && (rune(str[i+1]) < 'A' && rune(str[i+1]) > 'Z') && (rune(str[i+1]) < '0' && rune(str[i+1]) > '9')) {
				str1 += " ' "
				count++
				continue
			}
		}
		if string(str[i]) == "'" {
			str1 += " ' "
			count++
			continue
		}
		str1 += string(str[i])
	}
	if count%2 != 0 {
		fmt.Println("The number of single-quote must be odd-numbered.")
		os.Exit(0)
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
	return tab1
}

func revPonc(tab []string) []string {
	for i := 0; i < len(tab); i++ {
		if string(tab[i][len(tab[i])-1]) == "." || string(tab[i][len(tab[i])-1]) == ";" || string(tab[i][len(tab[i])-1]) == "," || string(tab[i][len(tab[i])-1]) == "!" || string(tab[i][len(tab[i])-1]) == "?" {
			if i+1 < len(tab) && string(tab[i+1][0]) == "'" {
				tab[i+1] = tab[i] + tab[i+1]
				tab[i] = ""
				tab = wash(tab)
				if i > 0 {
					i--
				}
			}
		}
		if string(tab[i][0]) == "." || string(tab[i][0]) == ":" || string(tab[i][0]) == ";" || string(tab[i][0]) == "," || string(tab[i][0]) == "!" || string(tab[i][0]) == "?" {
			if i > 0 && string(tab[i-1][len(tab[i-1])-1]) == "'" {
				tab[i-1] = tab[i-1] + tab[i]
				tab[i] = ""
				tab = wash(tab)
				if i > 0 {
					i--
				}
			}
		}
	}
	return tab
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
				tab1[i] = "An"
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
			fmt.Println("Please add two text files.")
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
			// Gestion Ponctuation
			tab1 = Ponct(tab)
			// Gestion "'"
			tab1 = Griffe(tab1)
			// Revision des Ponctuation
			tab1 = revPonc(tab1)
			// Gestion Voyelles
			tab1 = Vowel(tab1)
			// Gestion Resultat
			Result(out, tab1)
		}
	} else {
		fmt.Println("Please add two text files.")
	}
}

func isNum(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}
