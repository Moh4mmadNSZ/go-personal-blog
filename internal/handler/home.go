package handler

import (
	"html/template"
	"net/http"
)

var templates = template.Must(
	template.ParseGlob("templates/*.html"),
)

func Home(w http.ResponseWriter, r *http.Request) {

	templates.ExecuteTemplate(
		w,
		"index.html",
		nil,
	)

}

func About(w http.ResponseWriter, r *http.Request) {

	templates.ExecuteTemplate(
		w,
		"about.html",
		nil,
	)

}

func Blog(w http.ResponseWriter, r *http.Request) {

	templates.ExecuteTemplate(
		w,
		"blog.html",
		nil,
	)

}
