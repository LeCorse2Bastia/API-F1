package services

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Calendrier struct {
	SessionType      string `json:"session_type"`
	SessionName      string `json:"session_name"`
	DateStart        string `json:"date_start"`
	DateEnd          string `json:"date_end"`
	CircuitShortName string `json:"circuit_short_name"`
	CountryCode      string `json:"country_code"`
	CountryName      string `json:"country_name"`
	Location         string `json:"location"`
	Year             int    `json:"year"`
}

func GetCalendrier() (*[]Calendrier, int, error) {
	client := http.Client{
		Timeout: time.Second * 10,
	}

	req, reqErr := http.NewRequest(http.MethodGet, "https://api.openf1.org/v1/sessions?year=2024", nil)
	if reqErr != nil {
		log.Printf("GetCalendrier - Préparation de la requete error : %s\n", reqErr.Error())
		return nil, http.StatusInternalServerError, reqErr
	}

	res, resErr := client.Do(req)
	if resErr != nil {
		log.Printf("GetCalendrier - Appel API error : %s\n", resErr.Error())
		return nil, http.StatusInternalServerError, resErr
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		log.Printf("GetCalendrier - reponse API error : %d\n", res.StatusCode)
		return nil, res.StatusCode, reqErr
	}

	var calendrier []Calendrier

	jsonErr := json.NewDecoder(res.Body).Decode(&calendrier)
	if jsonErr != nil {
		log.Printf("GetCalendrier - Décodage JSON error : %s\n", jsonErr.Error())
		return nil, http.StatusInternalServerError, jsonErr
	}
	return &calendrier, http.StatusOK, nil
}
