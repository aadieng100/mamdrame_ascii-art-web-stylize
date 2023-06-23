package main

import (
	"html/template"
	"net/http"
	"strconv"
)

var text string
var banner string

type Ascii struct {
	Content string
}

type Data struct {
	Num string
	Str string
}

// Page d'acceuil
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if err := recover(); err != nil {
			ErrorHandler(w, http.StatusInternalServerError, "INTERNAL SERVER ERROR")
		}
	}()

	if r.URL.Path != "/" {
		ErrorHandler(w, http.StatusNotFound, "PAGE NOT FOUND")
		return
	}

	if r.Method != "GET" {
		ErrorHandler(w, http.StatusMethodNotAllowed, "METHOD NOT ALLOWED")
		return
	}

	Ascii := &Ascii{}

	Ascii.Content = ToAscii(text, banner)

	RenderTemplate(w, Ascii.Content)

}

func ErrorHandler(w http.ResponseWriter, n int, str string) {
	defer func() {
		if err := recover(); err != nil {
			http.Error(w, "INTERNAL SERVER ERROR", http.StatusInternalServerError)
		}
	}()
	data := &Data{}
	data.Num = strconv.Itoa(n)
	data.Str = str
	w.WriteHeader(n)
	tmpl, _ := template.ParseFiles("./templates/error.html")
	tmpl.Execute(w, data)
}

// Page /ascii-art
func AsciiHandler(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if err := recover(); err != nil {
			ErrorHandler(w, http.StatusInternalServerError, "INTERNAL SERVER ERROR")
		}
	}()

	if r.Method != "POST" {
		ErrorHandler(w, http.StatusMethodNotAllowed, "METHOD NOT ALLOWED")
		return
	}

	if r.URL.Path != "/ascii-art" {
		ErrorHandler(w, http.StatusNotFound, "PAGE NOT FOUND")
		return
	}

	text = r.FormValue("area")
	banner = r.FormValue("option")

	tab := []string{text, banner}
	if VerifyBanner(tab) == "Please use a valid banner." {
		ErrorHandler(w, http.StatusNotFound, "PAGE NOT FOUND")
		return
	}
	if !Allowed(text) {
		ErrorHandler(w, http.StatusBadRequest, "BAD REQUEST")
		return
	}

	Ascii := &Ascii{}

	Ascii.Content = ToAscii(text, banner)

	RenderTemplate(w, Ascii.Content)

}

// Traitement Ascii
func ToAscii(text string, banner string) string {
	tab := []string{text, banner}
	if Allowed(text) && VerifyBanner(tab) != "Please use a valid banner." {
		return Resolve(text, banner)
	}
	return ""
}

// Traitement requete et reponse
func RenderTemplate(w http.ResponseWriter, content interface{}) {
	tmpl1, _ := template.ParseFiles("./templates/index.html")
	tmpl1.Execute(w, content)
	// templates := template.Must(template.ParseGlob("./templates/*.html"))
	// templates.ExecuteTemplate(w, tmpl+".html", content)
}
