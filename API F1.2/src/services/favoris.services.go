package services

import (
	"encoding/json"
	"os"
)

var favorisFile = "favoris.json"

func loadFavoris() ([]Driver, error) {

	file, err := os.ReadFile(favorisFile)
	if err != nil {
		return []Driver{}, err
	}

	var favoris []Driver
	json.Unmarshal(file, &favoris)

	return favoris, nil
}

func saveFavoris(favoris []Driver) error {

	data, err := json.MarshalIndent(favoris, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(favorisFile, data, 0644)
}

func AddFavori(driver Driver) error {
	favoris, _ := loadFavoris()

	for _, d := range favoris {
		if d.DriverNumber == driver.DriverNumber {
			return nil
		}
	}

	favoris = append(favoris, driver)

	return saveFavoris(favoris)
}

func RemoveFavori(id int) error {

	favoris, _ := loadFavoris()

	newList := []Driver{}

	for _, d := range favoris {
		if d.DriverNumber != id {
			newList = append(newList, d)
		}
	}

	return saveFavoris(newList)
}

func GetFavoris() []Driver {

	favoris, err := loadFavoris()
	if err != nil {
		return []Driver{}
	}

	return favoris
}
