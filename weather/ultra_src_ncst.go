package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

type ultraSrtNcstResponse struct {
  Response struct {
    Header struct {
      ResultCode string `json:"resultCode"`
      ResultMsg  string `json:"resultMsg"`
    } `json:"header"`

    Body struct {
      Items struct {
        Item []ultraSrtNcstItem `json:"item"`
      } `json:"items"`
    } `json:"body"`
  } `json:"response"`
}

type ultraSrtNcstItem struct {
  BaseDate  string `json:"baseDate"`
  BaseTime  string `json:"baseTime"`
  Category  string `json:"category"`
  Nx        int    `json:"nx"`
  Ny        int    `json:"ny"`
  ObsrValue string `json:"obsrValue"`
}

func (c *Client) GetCurrent(point ForecastPoint) (Weather, error) {
	params := url.Values{}
	params.Set("serviceKey", c.apiKey)
	params.Set("dataType", "JSON")
	params.Set("numOfRows", "10")
	params.Set("pageNo", "1")
	
	baseDate, baseTime := getBaseNow();
	params.Set("base_date", baseDate)
	params.Set("base_time", baseTime)


	params.Set("nx", strconv.Itoa(point.Nx))
	params.Set("ny", strconv.Itoa(point.Ny))

	url := fmt.Sprintf(
		"%s/getUltraSrtNcst?%s",
		apiUrl,
		params.Encode(),
	)

	resp, err := c.http.Get(url)
	if err != nil {
		return Weather{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Weather{}, fmt.Errorf("API returned status: %s", resp.Status)
	}

	var result ultraSrtNcstResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Weather{}, err
	}

	if result.Response.Header.ResultCode != "00" {
		return Weather{}, fmt.Errorf(
			"API Result Code: %s (%s) [%s]", 
			result.Response.Header.ResultCode, 
			result.Response.Header.ResultMsg,
			url,
		)
	}

	var weather Weather

	for _, item := range result.Response.Body.Items.Item {
		switch item.Category {
		case "T1H":
			value, err := strconv.ParseFloat(item.ObsrValue, 64)
			if err != nil {
				return Weather{}, nil
			}
			weather.Temperature = value

		case "REH":
			value, err := strconv.ParseFloat(item.ObsrValue, 64)
			if err != nil {
				return Weather{}, nil
			}
			weather.Humadity = value

		case "WSD":
			value, err := strconv.ParseFloat(item.ObsrValue, 64)
			if err != nil {
				return Weather{}, nil
			}
			weather.WindSpeed = value

		case "PTY":
			value, err := strconv.Atoi(item.ObsrValue)
			if err != nil {
				return Weather{}, nil
			}
			weather.Rain.RainType = RainType(value)

		case "RN1":
			value, err := strconv.ParseFloat(item.ObsrValue, 64)
			if err != nil {
				return Weather{}, nil
			}
			weather.Rain.Precipitation = value
		}
	}

	return weather, nil
}
