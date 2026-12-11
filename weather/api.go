package weather

import (
	"fmt"
	"net/http"
)

const apiUrl = "https://apis.data.go.kr/1360000/VilageFcstInfoService_2.0"

func (c *Client) GetCurrent() (bool, error) {
	url := fmt.Sprintf(
		"%s/getUltraSrtNcst?serviceKey=%s",
		apiUrl,
		c.apiKey,
	)

	resp, err := c.http.Get(url)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
	
	}

	return true, nil
}
