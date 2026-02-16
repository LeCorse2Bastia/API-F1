package routes

import (
	"guide/controllers"
	"net/http"
)

func FavorisRoutes(router *http.ServeMux) {
	router.HandleFunc("/favoris", controllers.DisplayFavoris)
	router.HandleFunc("/add-favori", controllers.AddFavori)
	router.HandleFunc("/remove-favori", controllers.RemoveFavori)
}
