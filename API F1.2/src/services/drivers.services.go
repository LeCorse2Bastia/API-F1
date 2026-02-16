package services

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Driver struct {
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Images       string `json:"headshot_url"`
	DriverNumber int    `json:"driver_number"`
	FullName     string `json:"full_name"`
	TeamName     string `json:"team_name"`
}

func GetDrivers() (*[]Driver, int, error) {
	client := http.Client{
		Timeout: time.Second * 10,
	}

	req, reqErr := http.NewRequest(http.MethodGet, "https://api.openf1.org/v1/drivers?session_key=latest", nil)
	if reqErr != nil {
		log.Printf("GetDrivers - Préparation de la requete error : %s\n", reqErr.Error())
		return nil, http.StatusInternalServerError, reqErr
	}

	res, resErr := client.Do(req)
	if resErr != nil {
		log.Printf("GetDrivers - Appel API error : %s\n", resErr.Error())
		return nil, http.StatusInternalServerError, resErr
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		log.Printf("GetDrivers - reponse API error : %d\n", res.StatusCode)
		return nil, res.StatusCode, reqErr
	}

	var drivers []Driver

	jsonErr := json.NewDecoder(res.Body).Decode(&drivers)
	if jsonErr != nil {
		log.Printf("GetDrivers - Décodage JSON error : %s\n", jsonErr.Error())
		return nil, http.StatusInternalServerError, jsonErr
	}

	return &drivers, http.StatusOK, nil
}
