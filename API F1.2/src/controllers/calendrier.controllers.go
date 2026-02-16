package controllers

import (
	"guide/helper"
	"guide/services"
	"net/http"
)
func DisplayListCalendrier(w http.ResponseWriter, r *http.Request) {
	data, dataStatus, dataErr := services.GetCalendrier()
	if dataErr != nil || dataStatus != http.StatusOK {
		http.Error(w, "Erreur lors de la récupération du calendrier", dataStatus)
		return
	}
	helper.RenderTemplate(w, r, "calendrier", data)
}
