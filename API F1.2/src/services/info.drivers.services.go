package services

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type DriversInfo struct {
	DriverNumber  int    `json:"driver_number"`
	BroadcastName string `json:"broadcast_name"`
	FullName      string `json:"full_name"`
	NameAcronym   string `json:"name_acronym"`
	TeamName      string `json:"team_name"`
}

func GetDriversInfo(id int) (*[]DriversInfo, int, error) {
	client := http.Client{
		Timeout: time.Second * 10,
	}

	var URL string = fmt.Sprintf("https://api.openf1.org/v1/drivers?driver_number=%d&session_key=latest", id)

	req, reqErr := http.NewRequest(http.MethodGet, URL, nil)
	if reqErr != nil {
		log.Printf("GetDriversInfo - Préparation de la requete error : %s\n", reqErr.Error())
		return nil, http.StatusInternalServerError, reqErr
	}

	res, resErr := client.Do(req)
	if resErr != nil {
		log.Printf("GetDriversInfo - Appel API error : %s\n", resErr.Error())
		return nil, http.StatusInternalServerError, resErr
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		log.Printf("GetDriversInfo - reponse API error : %d\n", res.StatusCode)
		return nil, res.StatusCode, reqErr
	}

	var driversInfo []DriversInfo

	jsonErr := json.NewDecoder(res.Body).Decode(&driversInfo)
	if jsonErr != nil {
		log.Printf("GetDriversInfo - Décodage JSON error : %s\n", jsonErr.Error())
		return nil, http.StatusInternalServerError, jsonErr
	}
	return &driversInfo, http.StatusOK, nil
}
