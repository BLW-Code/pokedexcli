package pokeapi

import (
	"net/http"
	"time"
	"github.com/BLW-Code/pokedexcli/internal/pokecache"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type PokeAPI struct {
	httpClient http.Client
	cache		*pokecache.Cache	
}

func NewPokeAPI(httpTimeout, cacheDuration time.Duration) *PokeAPI {
	return &PokeAPI{
		httpClient: http.Client{
			Timeout: httpTimeout,
		},
		cache: pokecache.NewCache(cacheDuration),
	}
}

func fetchJSON[T any](p *PokeAPI, baseUrl, url string) (T, error) {
	var zero T
	if !strings.Contains(url, baseUrl) {
		
		return zero, fmt.Errorf("Invalid URL: %s; Expected URL to contain %s", url, baseUrl)
	}
	resStruct := zero
	val, present := p.cache.Get(url)

	if present {
		err := json.Unmarshal(val, &resStruct)
		if err != nil {
			return zero, err
		}

		return resStruct, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return zero, err
	}
	
	res, err := p.httpClient.Do(req)
	if err != nil {
		return zero, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return zero, fmt.Errorf("PokeAPI returned status %d", res.StatusCode)
	}
	
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return zero, err
	}

	err = json.Unmarshal(body, &resStruct)
	if err != nil {
		return zero, err
	}
	p.cache.Add(url, body)

	return resStruct, nil
}