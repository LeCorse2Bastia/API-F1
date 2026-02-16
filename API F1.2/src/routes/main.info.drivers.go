package routes

import (
	"guide/controllers"
	"net/http"
)

func InfoDriversRouter(mainRouter *http.ServeMux) {
	mainRouter.HandleFunc("/infodrivers", controllers.DisplayInfoDrivers)
}
