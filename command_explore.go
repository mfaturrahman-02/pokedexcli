package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type RespLocation struct {
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func fetchLocation(locationName string) (RespLocation, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + locationName

	cacheData, ok := pokeCache.Get(url)
	if ok {
		var locationResp RespLocation
		err := json.Unmarshal(cacheData, &locationResp)
		if err != nil {
			return RespLocation{}, err
		}
		return locationResp, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return RespLocation{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return RespLocation{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return RespLocation{}, err
	}

	var locationResp RespLocation
	if err := json.Unmarshal(data, &locationResp); err != nil {
		return RespLocation{}, err
	}

	pokeCache.Add(url, data)
	return locationResp, nil
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}
	name := args[0]

	location, err := fetchLocation(name)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", location.Name)
	fmt.Println("Found Pokemon:")
	for _, enc := range location.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}
	return nil
}
