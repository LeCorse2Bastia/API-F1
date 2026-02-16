package routes

import (
	"guide/controllers"
	"net/http"
)

func CalendrierRouter(mainRouter *http.ServeMux) {
	mainRouter.HandleFunc("/calendrier", controllers.DisplayListCalendrier)
}
