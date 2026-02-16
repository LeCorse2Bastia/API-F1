package services

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type ResultClassement struct {
	Date string `json:"date"`
	DriverNumber int `json:"driver_number"`
	Position     int `json:"position"`

}

func GetClassement() (*[]ResultClassement, int, error) {
	client := http.Client{
		Timeout: time.Second * 10,
	}

	req, reqErr := http.NewRequest(http.MethodGet, "https://api.openf1.org/v1/position?session_key=latest", nil)
	if reqErr != nil {
		log.Printf("GetClassement - Préparation de la requete error : %s\n", reqErr.Error())
		return nil, http.StatusInternalServerError, reqErr
	}

	res, resErr := client.Do(req)
	if resErr != nil {
		log.Printf("GetClassement - Appel API error : %s\n", resErr.Error())
		return nil, http.StatusInternalServerError, resErr
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		log.Printf("GetClassement - reponse API error : %d\n", res.StatusCode)
		return nil, res.StatusCode, reqErr
	}

	var classement []ResultClassement

	jsonErr := json.NewDecoder(res.Body).Decode(&classement)
	if jsonErr != nil {
		log.Printf("GetClassement - Décodage JSON error : %s\n", jsonErr.Error())
		return nil, http.StatusInternalServerError, jsonErr
	}

	return &classement, http.StatusOK, nil

}