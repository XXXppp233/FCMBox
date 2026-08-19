package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type FCMPost struct {
	Action   string `json:"action"`
	Service  string `json:"service"`
	Overview string `json:"overview"`
	Data     any    `json:"data"`
	Image    string `json:"image"`
}

var (
	furl  string
	fauth string
)

func init() {
	furl = os.Getenv("FCM_URL")
	fauth = os.Getenv("FCM_AUTH")
	if furl == "" {
		log.Fatal("Missing FCM URL")
	}
	if fauth == "" {
		log.Fatal("Missing FCM AUTH")
	}
}

func PostFCM(post FCMPost) error {
	body, err := json.Marshal(post)
	if err != nil {
		fmt.Println("Error marshalling FCMPost:", err)
		return err
	}
	req, _ := http.NewRequest("POST", furl, bytes.NewReader(body))
	req.Header.Set("Authorization", fauth)
	resp, err := http.DefaultClient.Do(req)
	defer resp.Body.Close()
	if err != nil {
		fmt.Println("Error sending FCM request:", err)
		return err
	}
	fmt.Println("FCM response status:", resp.Status)
	data, _ := io.ReadAll(resp.Body)
	fmt.Println(string(data))
	return nil
}
