package controllers

import (
	"guide/helper"
	"guide/services"
	"net/http"
	"strconv"
	"strings"
)

func DisplayListDrivres(w http.ResponseWriter, r *http.Request) {
	data, dataStatus, dataErr := services.GetDrivers()
	if dataErr != nil || dataStatus != http.StatusOK {
		helper.RenderTemplate(w, r, "error", map[string]string{"Message": "Erreur lors de la récupération des pilotes"})
		return
	}

	// Pagination
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 10

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && (l == 10 || l == 20 || l == 30) {
			limit = l
		}
	}

	// Collecter les équipes uniques
	teams := make(map[string]bool)
	for _, driver := range *data {
		teams[driver.TeamName] = true
	}
	var teamList []string
	for team := range teams {
		teamList = append(teamList, team)
	}

	// Pagination logic
	totalItems := len(*data)
	totalPages := (totalItems + limit - 1) / limit

	if page > totalPages {
		page = totalPages
	}
	if page < 1 {
		page = 1
	}

	start := (page - 1) * limit
	end := start + limit
	if end > totalItems {
		end = totalItems
	}

	paginatedDrivers := (*data)[start:end]

	templateData := struct {
		Drivers     []services.Driver
		Teams       []string
		Query       string
		Team        string
		CurrentPage int
		TotalPages  int
		Limit       int
		TotalItems  int
	}{
		Drivers:     paginatedDrivers,
		Teams:       teamList,
		Query:       "",
		Team:        "",
		CurrentPage: page,
		TotalPages:  totalPages,
		Limit:       limit,
		TotalItems:  totalItems,
	}

	helper.RenderTemplate(w, r, "list_drivers", templateData)
}

func DisplaySearchDrivers(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(strings.ToLower(r.FormValue("query")))
	team := strings.TrimSpace(r.FormValue("team"))
	data, dataStatus, dataErr := services.GetDrivers()
	if dataErr != nil || dataStatus != http.StatusOK {
		helper.RenderTemplate(w, r, "error", map[string]string{"Message": "Erreur lors de la récupération des pilotes"})
		return
	}

	resultSearch := []services.Driver{}
	for _, item := range *data {
		matchesQuery := query == "" || strings.Contains(strings.ToLower(item.FullName), query) || strings.Contains(strings.ToLower(item.TeamName), query)
		matchesTeam := team == "" || strings.EqualFold(item.TeamName, team)
		if matchesQuery && matchesTeam {
			resultSearch = append(resultSearch, item)
		}
	}

	// Pagination
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 10

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && (l == 10 || l == 20 || l == 30) {
			limit = l
		}
	}

	// Collecter les équipes uniques
	teams := make(map[string]bool)
	for _, driver := range *data {
		teams[driver.TeamName] = true
	}
	var teamList []string
	for t := range teams {
		teamList = append(teamList, t)
	}

	// Pagination logic
	totalItems := len(resultSearch)
	totalPages := (totalItems + limit - 1) / limit

	if page > totalPages && totalPages > 0 {
		page = totalPages
	}
	if page < 1 {
		page = 1
	}

	start := (page - 1) * limit
	end := start + limit
	if end > totalItems {
		end = totalItems
	}

	paginatedDrivers := resultSearch[start:end]

	templateData := struct {
		Drivers     []services.Driver
		Teams       []string
		Query       string
		Team        string
		CurrentPage int
		TotalPages  int
		Limit       int
		TotalItems  int
	}{
		Drivers:     paginatedDrivers,
		Teams:       teamList,
		Query:       query,
		Team:        team,
		CurrentPage: page,
		TotalPages:  totalPages,
		Limit:       limit,
		TotalItems:  totalItems,
	}

	helper.RenderTemplate(w, r, "list_drivers", templateData)

}
