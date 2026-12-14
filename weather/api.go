package weather

import (
	"strconv"
	"time"
	"fmt"
)

type universialResponse struct {
  Response struct {
    Header struct {
      ResultCode string `json:"resultCode"`
      ResultMsg  string `json:"resultMsg"`
    } `json:"header"`

    Body struct {
      Items struct {
        Item []responseItem `json:"item"`
      } `json:"items"`
    } `json:"body"`
  } `json:"response"`
}

type responseItem struct {
  BaseDate  string `json:"baseDate"`
  BaseTime  string `json:"baseTime"`
  Category  string `json:"category"`
  Nx        int    `json:"nx"`
  Ny        int    `json:"ny"`
  ObsrValue string `json:"obsrValue"`
}

func getBaseNow() (string, string) {
	now := time.Now()
  if now.Minute() < 40 {
    now = now.Add(-time.Hour)
  }

	base := now.Truncate(time.Hour)
	return base.Format("20060102"), base.Format("1504")
}

func (r *universialResponse) getValue(category string) (string, error) {
	for _, item := range r.Response.Body.Items.Item {
		if item.Category == category {
			return item.ObsrValue, nil
		}
	}
	return "", fmt.Errorf("Failed to get %s", category)
}

func (r *universialResponse) getIntValue(category string) (int, error) {
	value, err := r.getValue(category)
	if err != nil {
		return 0, err
	}
	conv, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}

	return conv, nil
}

func (r *universialResponse) getFloatValue(category string) (float64, error) {
	value, err := r.getValue(category)
	if err != nil {
		return 0, err
	}
	conv, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, err
	}

	return conv, nil
}

func (r* universialResponse) getForecast() (Forecast, error) {
	var forecast Forecast

	weather, err := r.getWeather()
	if err != nil {
		return Forecast{}, err
	}
	forecast.Weather = weather

	forecast.TempMax, err = r.getFloatValue("TMX")
	if err != nil {
		return Forecast{}, err
	}

	forecast.TempMin, err = r.getFloatValue("TMN")
	if err != nil {
		return Forecast{}, err
	}

	forecast.ChanceOfRain, err = r.getFloatValue("POP")
	if err != nil {
		return Forecast{}, err
	}

	forecast.SkyCode, err = r.getIntValue("SKY")
	if err != nil {
		return Forecast{}, err
	}

	return forecast, nil
}

func (r *universialResponse) getWeather() (Weather, error) {
	var weather Weather
		
	var err error

	weather.Temperature, err = r.getFloatValue("T1H")
	if err != nil {
		weather.Temperature, err = r.getFloatValue("TMP")
		if err != nil {
			return Weather{}, err
		}
	}

	weather.Humadity, err = r.getFloatValue("REH")
	if err != nil {
		return Weather{}, err
	}

	weather.WindSpeed, err = r.getFloatValue("WSD")
	if err != nil {
		return Weather{}, err
	}

	weather.Rain, err = r.getRain();
	if err != nil {
		return Weather{}, err
	}

	return weather, nil
}

func (r *universialResponse) getRain() (Rain, error) {
	var rain Rain
	var err error
	
	value, err := r.getIntValue("PTY")
	if err != nil {
		return Rain{}, err
	}
	rain.RainType = RainType(value)

	rain.Precipitation, err = r.getFloatValue("RN1")
	if err != nil {
		rain.Precipitation, err = r.getFloatValue("PCP")
		if err != nil {
			return Rain{}, err
		}
	}

	return rain, nil
}
