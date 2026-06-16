package checker

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// 解析 ip-api.com 的返回数据
type IPAPIResponse struct {
	Status string  `json:"status"`
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
}

func GetLocationByIP(ip string) ([]float64, error) {
	if ip == "127.0.0.1" || ip == "localhost" {
		return []float64{20.0, 150.0}, nil
	}

	url := fmt.Sprintf("http://ip-api.com/json/%s?fields=status,lat,lon", ip)

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var geo IPAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&geo); err != nil {
		return nil, err
	}

	if geo.Status != "success" {
		return nil, fmt.Errorf("IP定位失败")
	}

	return []float64{geo.Lat, geo.Lon}, nil
}
