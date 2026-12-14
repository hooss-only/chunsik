package weather

import (
	"strconv"
	"time"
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

func (r *universialResponse) getValue(category string) string {
	for _, item := range r.Response.Body.Items.Item {
		if item.Category == category {
			return item.ObsrValue
		}
	}
	return ""
}

func (r *universialResponse) getWeather() (Weather, error) {
	var weather Weather

	value, err := strconv.ParseFloat(r.getValue("T1H"), 64)
	if err != nil {
		return Weather{}, err
	}
	weather.Temperature = value;

	value, err = strconv.ParseFloat(r.getValue("REH"), 64)
	if err != nil {
		return Weather{}, err
	}
	weather.Humadity = value;

	value, err = strconv.ParseFloat(r.getValue("WSD"), 64)
	if err != nil {
		return Weather{}, err
	}
	weather.WindSpeed = value;

	rain, err := r.getRain();
	if err != nil {
		return Weather{}, err
	}
	weather.Rain = rain

	return weather, nil
}

func (r *universialResponse) getRain() (Rain, error) {
	var rain Rain
	
	value, err := strconv.Atoi(r.getValue("PTY"))
	if err != nil {
		return Rain{}, err
	}
	rain.RainType = RainType(value)

	valuef, err := strconv.ParseFloat(r.getValue("WSD"), 64)
	if err != nil {
		return Rain{}, err
	}
	rain.Precipitation = valuef;

	return rain, nil
}
