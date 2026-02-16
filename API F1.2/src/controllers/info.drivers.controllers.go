package controllers

import (
	"fmt"
	"guide/helper"
	"guide/services"
	"net/http"
	"strconv"
)

func DisplayInfoDrivers(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	fmt.Println("ID du pilote demandé :", id)
	idNbr, err := strconv.Atoi(id)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	data, dataStatus, dataErr := services.GetDriversInfo(idNbr)
	if dataErr != nil || dataStatus != http.StatusOK {
		http.Error(w, "Erreur lors de la récupération des informations des pilotes", dataStatus)
		return
	}
	helper.RenderTemplate(w, r, "info_drivers", data)
}
