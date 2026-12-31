package pokeapi

type locationAreaList struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string    `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func (pAPI *PokeAPI) GetLocationAreas(url string) (locationAreaList, error) {
	baseUrl := "https://pokeapi.co/api/v2/location-area/"

	return fetchJSON[locationAreaList](pAPI, baseUrl, url)
}