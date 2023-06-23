package main

import (
	"io/ioutil"
)

// Verifie si le banner est correct
func VerifyBanner(tab []string) string {
	file, err := ioutil.ReadFile("banners/" + tab[1] + ".txt")
	if err != nil {
		return "Please use a valid banner."
	}
	banner := string(file)
	return banner
}

// Verifie si l'argument contient des caractères permis
func Allowed(s string) bool {
	for _, car := range s {
		if car != 10 && car != 13 && (car < 32 || car > 126) {
			return false
		}
	}
	return true
}
