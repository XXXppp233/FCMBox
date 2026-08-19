package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
)

var ipurl string

func init() {
	ipurl = os.Getenv("IP_URL")
	if ipurl == "" {
		ipurl = "http://ipinfo.io"
	}
}

func ipquery() (any, error) {
	req, _ := http.NewRequest("GET", ipurl, nil)
	resp, err := http.DefaultClient.Do(req)
	defer resp.Body.Close()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var result any
	json.Unmarshal(data, &result)
	return result, nil
}
