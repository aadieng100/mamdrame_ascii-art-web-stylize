package main

import (
	"strings"
)

func Resolve(text string, banner string) string {
	args := []string{text, banner}
	VerifyBanner(args)
	if args[0] != "" {
		return ToStrAsci(args)
	}
	return ""
}

// ***************** FUNCTION TO GET THE STRING ASCII RESULT **********************************************************
func ToStrAsci(args []string) string {
	banner := VerifyBanner(args)
	doubleTabByte := Spliter(args[0])
	doubleTabString := BannerTab(banner)
	finalString := Printer(doubleTabByte, doubleTabString)
	return finalString

}

func DelByte13(s string) string {
	str := ""
	for i := range s {
		if s[i] != 13 {
			if s[i] == 10 {
				str += "\\n"
				continue
			}
			str += string(s[i])
		}
	}
	return str
}

// Pour avoir un double tableau de bytes ex : [[10 100] [] [11 45]]
func Spliter(s string) [][]byte {
	s = DelByte13(s)
	bytes := [][]byte{}
	tab := strings.Split(s, "\\n")
	//Quand on a "ejfg\n\nafhb" alors
	//ex: ["ejfg" "" "afhb"]
	for _, word := range tab {
		b := []byte(word)
		bytes = append(bytes, b)
	}
	//ex: en byte = [[10 100] [] [11 45]]
	return bytes
}

// Creer un string avec les caracteres qui sera afficher a la fin du programme
func Printer(doubleTabByte [][]byte, doubleTabString [][]string) string {
	//Le string final
	finalString := ""
	//Nombre de tableau vide dans le doubletableau byte
	numberOfnil := 0
	//Pour chaque tab dans doubleTabByte ex : [[10 100] [] [11 45]]
	for i := 0; i < len(doubleTabByte); i++ {
		elems := doubleTabByte[i]
		if len(elems) == 0 {
			numberOfnil++
			//Si tout les elements dans le doubleTableauByte sont des tableaux vides
			//Pas besoin d'ajouter un retour a la ligne de plus ex: [[] [] []] = 3 retour a la ligne
			if i == len(doubleTabByte)-1 && numberOfnil == len(doubleTabByte) {
				break
			}
			finalString += "\n"
		}
		//Pour les huits lignes des caracteres dans le banner
		for k := 0; k < 8; k++ {
			//Procède successivement à ajouter chaque ligne des caracteres à imprimer
			for j := 0; j < len(elems); j++ {
				//L'index dans le tableau string - 32 (ex: Dex(espace) = 32)
				//32 - 32 = 0 qui correspond au premier tableau dans le double tabString
				iInTabString := int(elems[j]) - 32
				//Avec le k correspondant a la ligne dans le tableau du doubletableau
				finalString += string(doubleTabString[iInTabString][k])
			}
			lastString := len(finalString) - 1
			//Pour eviter d'avoir deux anti-slash ou+ qui se suivent sans etre demander
			if rune(finalString[lastString]) != '\n' {
				finalString += "\n"
			}
		}
	}
	return finalString
}

// Cette fonction me permet d'avoir un double-tableau string
// comme suit [["premiere line","deuxi...","...huitième line"], ["pr...ne"]...]
// Avec les elements de standard.txt
func BannerTab(banner string) [][]string {
	simpleTab := []string{}
	doubleTab := [][]string{}
	lineCharacters := ""
	for i := 1; i < len(banner); i++ {
		if rune(banner[i]) != '\n' && rune(banner[i]) != '\r' {
			lineCharacters += string(banner[i])
		}
		if rune(banner[i]) == '\n' && lineCharacters != "" {
			simpleTab = append(simpleTab, lineCharacters)
			lineCharacters = ""
		}
		if len(simpleTab) == 8 {
			doubleTab = append(doubleTab, simpleTab)
			simpleTab = nil
		}
	}
	return doubleTab
}
