package routes

import (
	"guide/controllers"
	"net/http"
)

func driverRouter(mainRouter *http.ServeMux) {
	mainRouter.HandleFunc("/drivers", controllers.DisplayListDrivres)

	mainRouter.HandleFunc("/drivers/search", controllers.DisplaySearchDrivers)
}
