package routes

import (
	"guide/controllers"
	"net/http"
)

func ResultClassementRouter(mainRouter *http.ServeMux) {
	mainRouter.HandleFunc("/classement", controllers.DisplayListResultClassement)
}
