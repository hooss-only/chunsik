package weather

type ForecastPoint struct {
	Nx 		int
	Ny 		int
	Name 	string
}

type BaseTime struct {
	Date string
	Time string
}

type Weather struct {
	Temperature float64
	Humidity 		float64
	WindSpeed		float64
	Rain
}

type Forecast struct {
	Weather
	TempMax 			float64
	TempMin 			float64
	SkyCode 			int
	ChanceOfRain 	float64
}
