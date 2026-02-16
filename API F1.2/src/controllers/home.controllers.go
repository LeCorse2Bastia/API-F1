package controllers

import (
	"guide/helper"
	"net/http"
)

func DisplayHome(w http.ResponseWriter, r *http.Request) {
	helper.RenderTemplate(w, r, "home", nil)
}

func DisplayAbout(w http.ResponseWriter, r *http.Request) {
	helper.RenderTemplate(w, r, "about", nil)
}
