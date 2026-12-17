package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)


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

	var result universialResponse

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

	return result.getWeather()
}
