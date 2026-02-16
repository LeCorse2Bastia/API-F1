package controllers

import (
	"fmt"
	"guide/helper"
	"guide/services"
	"net/http"
	"strconv"
)

func AddFavori(w http.ResponseWriter, r *http.Request) {

	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	drivers, _, _ := services.GetDrivers()
	fmt.Println(idStr)
	for _, d := range *drivers {
		if d.DriverNumber == id {
			err := services.AddFavori(d)
			if err != nil {
				http.Error(w, "Erreur ajout favori", http.StatusInternalServerError)
				return
			}
			break
		}
	}

	http.Redirect(w, r, "/drivers", http.StatusSeeOther)
}

func RemoveFavori(w http.ResponseWriter, r *http.Request) {

	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	err := services.RemoveFavori(id)
	if err != nil {
		http.Error(w, "Erreur suppression favori", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/favoris", http.StatusSeeOther)
}

func DisplayFavoris(w http.ResponseWriter, r *http.Request) {
	data := services.GetFavoris()
	helper.RenderTemplate(w, r, "favoris", data)
}
