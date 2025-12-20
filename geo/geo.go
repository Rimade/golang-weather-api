package geo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type GeoData struct {
	City string `json:"city"`
}

func GetMyLocation(city string) (*GeoData, error) {
	if city != "" {
		return &GeoData{
			City: city,
		}, nil
	}
	res, err := http.Get("https://ipapi.co/json/")
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, errors.New(res.Status)
	}

	body, err := io.ReadAll(res.Body)

	if err != nil {
		return nil, err
	}
	var geo GeoData

	if err := json.Unmarshal(body, &geo); err != nil {
		return nil, fmt.Errorf("failed to unmarshal geo data: %w", err)
	}

	return &geo, nil
}
