package main

import (
	"demo/weather/geo"
	"demo/weather/weather"
	"flag"
	"fmt"
	"os"
)

func main() {
	city := flag.String("city", "", "User city")
	format := flag.Int("format", 1, "Формат вывода погоды")
	flag.Parse()

	geoData, err := geo.GetMyLocation(*city)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Detected city: %s\n", geoData.City)

	weatherData := weather.GetWeatherData(*geoData, *format)

	fmt.Println(weatherData)
}
