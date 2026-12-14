package weather

import (
	"encoding/json"
	"fmt"
	"time"
	"net/http"
	"net/url"
	"strconv"
)

func (c *Client) GetForecast(point ForecastPoint, base BaseTime) (Forecast, error) {
	params := url.Values{}
	params.Set("serviceKey", c.apiKey)
	params.Set("dataType", "JSON")
	params.Set("numOfRows", "12")
	params.Set("pageNo", "1")
	
	params.Set("base_date", base.Date)
	params.Set("base_time", base.Time)

	params.Set("nx", strconv.Itoa(point.Nx))
	params.Set("ny", strconv.Itoa(point.Ny))

	url := fmt.Sprintf(
		"%s/getVilageFcst?%s",
		apiUrl,
		params.Encode(),
	)

	resp, err := c.http.Get(url)
	if err != nil {
		return Forecast{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Forecast{}, fmt.Errorf("API returned status: %s", resp.Status)
	}

	var result universialResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Forecast{}, err
	}

	if result.Response.Header.ResultCode != "00" {
		return Forecast{}, fmt.Errorf(
			"API Result Code: %s (%s) [%s]", 
			result.Response.Header.ResultCode, 
			result.Response.Header.ResultMsg,
			url,
		)
	}
	
	return result.getForecast()
}

func GetVilageFcstBaseNow() BaseTime {
	target := time.Now().In(kst).Add(-12 * time.Minute)
	hour := target.Hour()

	if hour < 2 {
		yesterday := target.AddDate(0, 0, -1)
		return BaseTime {
			Date: yesterday.Format("20060102"),
			Time: "2300",
		}
	}

	baseHour := ((hour - 2) / 3) * 3 + 2
	return BaseTime {
		Date: target.Format("20060102"), 
		Time: fmt.Sprintf("%02d00", baseHour),
	}
}
