package controllers

import (
	"guide/helper"
	"guide/services"
	"net/http"
	"strconv"
	"strings"
)

func DisplayListResultClassement(w http.ResponseWriter, r *http.Request) {
	data, dataStatus, dataErr := services.GetClassement()
	if dataErr != nil || dataStatus != http.StatusOK {
		helper.RenderTemplate(w, r, "error", map[string]string{"Message": "Erreur lors de la récupération des classements"})
		return
	}

	// Filtres
	positionStr := r.FormValue("position")
	date := strings.TrimSpace(r.FormValue("date"))

	filtered := []services.ResultClassement{}
	for _, result := range *data {
		matchesPosition := positionStr == "" || strconv.Itoa(result.Position) == positionStr
		matchesDate := date == "" || strings.Contains(result.Date, date)
		if matchesPosition && matchesDate {
			filtered = append(filtered, result)
		}
	}

	templateData := struct {
		Results  []services.ResultClassement
		Position string
		Date     string
	}{
		Results:  filtered,
		Position: positionStr,
		Date:     date,
	}

	helper.RenderTemplate(w, r, "results_classement", templateData)
}
