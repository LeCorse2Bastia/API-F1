package routes

import (
	"guide/controllers"
	"net/http"
)

// MainRouter initialise et retourne le routeur principal de l'application
func MainRouter() *http.ServeMux {

	// Création du routeur principal
	mainRouter := http.NewServeMux()

	// Route d'accueil
	mainRouter.HandleFunc("/", controllers.DisplayHome)
	// Route à propos
	mainRouter.HandleFunc("/about", controllers.DisplayAbout)

	// Enregistrement des routes
	driverRouter(mainRouter)
	ResultClassementRouter(mainRouter)
	CalendrierRouter(mainRouter)
	InfoDriversRouter(mainRouter)
	FavorisRoutes(mainRouter)

	// Configuration du serveur de fichiers statiques (CSS, images, etc.)
	fileServerHandler := http.FileServer(http.Dir("../assets"))

	// Route permettant de servir les fichiers statiques via /static/
	mainRouter.Handle("/static/", http.StripPrefix("/static/", fileServerHandler))

	return mainRouter
}
