package main

import (
	"fmt"
	"io/ioutil"
	"log"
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
			// Recuperation du texte dans le premier fichier texte
			file, _ := ioutil.ReadFile(inp)
			content := string(file)
			// Placement de tout les mots separer par un espace dans le tableau
			var tab []string
			var tab1 []string
			var tmp []string
			test := []string{"(cap)", "(low)", "(bin)", "(hex)", "(up)"}
			var str string
			var str1 string
			// b := 0
			// n est l'index de l'instance
			n := 0
			// x est le nombre de mot a modifié
			x := 0
			for i := 0; i < len(content); i++ {
				for string(content[i]) != " " && string(content[i]) != "(" {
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
				// Je met dans le tableau comme suit [..., "(cap, 10)", "'I am xander'", ...]
				if string(content[i]) == "(" {
					for string(content[i]) != ")" {
						str += string(content[i])
						i++
						if i == len(content)-1 && string(content[i]) != ")" {
							fmt.Println("Parentheses must be closed")
							return
						}
					}
					str += ")"
					tab = append(tab, str)
					str = ""
				}
				if string(content[i]) == "'" {
					for string(content[i]) != "'" {
						str += string(content[i])
						i++
					}
				}
				if i == len(content)-1 && str != "" {
					tab = append(tab, str)
				}
			}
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
										fmt.Println("Please make number only number in instance")
										return
									}
									m += string(a[i])
									i++
								}
								x, _ = strconv.Atoi(m)
								if x == 0 {
									fmt.Println("Please enter a number superior than 0 in instances")
									return
								}
							}
						}
					}
					if a[len(a)-(len(m)+2)] == '-' {
						fmt.Println("Number in instance can't be negative")
						return
					}
					if len(tab[i]) > 5 && (string(tab[i][:4]) == "(bin" || string(tab[i][:4]) == "(hex") {
						fmt.Println("Only (up), (low), (cap) can take <number>")
						return
					}
					for _, word := range test {
						if tab[i] == word {
							for j := range test {
								if i+1 < len(tab)-1 && tab[i+1] == test[j] {
									fmt.Println("Two or more instances can't follow each other")
									return
								}
								if i > 0 && tab[i-1] == test[j] {
									fmt.Println("Two or more instances can't follow each other")
									return
								}
							}
						}
					}
					// Gestion instances
					if n >= x && tab[n] != tab[0] {
						if str1 == "up" {
							if x != 0 {
								for i := n - 1; i >= n-x; i-- {
									tab[i] = strings.ToUpper(tab[i])
									tab[n] = ""
									str1 = ""
								}
							} else {
								tab[n-1] = strings.ToUpper(tab[n-1])
								str1 = ""
								tab[n] = ""
							}
							x = 0
						} else if str1 == "low" {
							if x != 0 {
								for i := n - 1; i >= n-x; i-- {
									tab[i] = strings.ToLower(tab[i])
									str1 = ""
									tab[n] = ""
								}
							} else {
								tab[n-1] = strings.ToLower(tab[n-1])
								str1 = ""
								tab[n] = ""
							}
							x = 0
						} else if str1 == "cap" {
							if x != 0 {
								for i := n - 1; i >= n-x; i-- {
									tab[i] = strings.Title(tab[i])
									str1 = ""
									tab[n] = ""
								}
							} else {
								tab[n-1] = strings.Title(tab[n-1])
								str1 = ""
								tab[n] = ""
							}
							x = 0
						} else if str1 == "hex" {
							num := tab[n-1]
							dec, err := strconv.ParseInt(num, 16, 64)
							if err != nil {
								fmt.Println("The caractere cannot be convert to decimal")
								return
							}
							tab[n-1] = strconv.Itoa(int(dec))
							str1 = ""
							tab[n] = ""
						} else if str1 == "bin" {
							num := tab[n-1]
							dec, err := strconv.ParseInt(num, 2, 64)
							if err != nil {
								fmt.Println("The caractere cannot be convert to decimal")
								return
							}
							tab[n-1] = strconv.Itoa(int(dec))
							str1 = ""
							tab[n] = ""
						}
						for i := 0; i < len(tab); i++ {
							if tab[i] != "" {
								tmp = append(tmp, tab[i])
							}
						}
						tab = nil
						tab = tmp
						tmp = nil
					} else {
						fmt.Println("Number of words to modify is superior than number of word")
						return
					}
				}
			}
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
			for i := 0; i < len(tab1); i++ {
				if tab1[i] == "," || tab1[i] == "." || tab1[i] == "!" || tab1[i] == "?" || tab1[i] == ":" || tab1[i] == ";" {
					tab1[i-1] = tab1[i-1] + tab1[i]
					tab1[i] = ""
				}
				if tab1[i] == "!?" {
					tab1[i-1] = tab1[i-1] + tab1[i]
				}
			}
			for i := 0; i < len(tab1); i++ {
				if tab1[i] != "" {
					tmp = append(tmp, tab1[i])
				}
			}
			tab1 = nil
			tab1 = tmp
			tmp = nil
			for i := 0; i < len(tab1); i++ {
				if string(tab1[i][0]) == "." || string(tab1[i][0]) == "," || string(tab1[i][0]) == "!" || string(tab1[i][0]) == "?" || string(tab1[i][0]) == ":" || string(tab1[i][0]) == ";" {
					if i != len(tab1)-1 && string(tab1[i][1]) != "." {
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
				if string(tab1[i]) == "..." || string(tab1[i]) == "?!" {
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
			pair := 0
			for i := 0; i < len(tab1); i++ {
				if string(tab1[i]) == "'" {
					pair++
					if i+1 != len(tab1)-1 {
						tab1[i+1] = tab1[i] + tab1[i+1]
						tab1[i] = ""
					}
					if pair == 1 && string(tab1[i][0]) == "'" {
						tab1[i-1] = tab1[i-1] + tab1[i]
						tab1[i] = ""
					}
				}
				pair = 0
			}
			// for i := 0; i < len(tab1); i++ {
			// 	if string(tab1[i]) == "'" && i != len(tab1)-1 && i+1 != len(tab1)-1 {
			// 		tab1[i+1] = tab1[i] + tab1[i+1]
			// 		b = i
			// 		tab1[i] = ""
			// 	}
			// }
			// for i := 0; i < len(tab1); i++ {
			// 	if i > b+1 && string(tab1[i][0]) == "'" && i != len(tab1)-1 && i+1 != len(tab1)-1 {
			// 		tab1[i-1] = tab1[i-1] + tab1[i]
			// 		tab1[i] = ""
			// 	}
			// }
			// for i := 0; i < len(tab1); i++ {
			// 	if i > 0 && i == len(tab1)-1 && string(tab1[i]) == "'" {
			// 		tab1[i-1] = tab1[i-1] + tab1[i]
			// 		tab1[i] = ""
			// 	}
			// }
			// for i := 0; i < len(tab1); i++ {
			// 	if tab[i] == "'" && i+1 == len(tab1)-1 {
			// 		tab1[i+1] = tab1[i] + tab1[i+1]
			// 		tab1[i] = ""
			// 	}
			// }
			for i := 0; i < len(tab1); i++ {
				if tab1[i] != "" {
					tmp = append(tmp, tab1[i])
				}
			}
			tab1 = nil
			tab1 = tmp
			for i := 0; i < len(tab1); i++ {
				if tab1[i] == "a" && (string(tab1[i+1][0]) == "a" || string(tab1[i+1][0]) == "e" || string(tab1[i+1][0]) == "i" || string(tab1[i+1][0]) == "o" || string(tab1[i+1][0]) == "u" || string(tab1[i+1][0]) == "h") {
					tab1[i] = "an"
				}
				if tab1[i] == "A" && (string(tab1[i+1][0]) == "a" || string(tab1[i+1][0]) == "e" || string(tab1[i+1][0]) == "i" || string(tab1[i+1][0]) == "o" || string(tab1[i+1][0]) == "u" || string(tab1[i+1][0]) == "h") {
					tab1[i] = "An"
				}
			}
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

	} else {
		fmt.Println("Please add two text files")
	}
}

func isNum(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}
