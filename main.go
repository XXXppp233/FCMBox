package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("start at", time.Now())
	result, err := ipquery()
	if err != nil {
		fmt.Println("Error querying IP:", err)
		return
	}

	err = PostFCM(FCMPost{
		Action:   "message",
		Service:  "Cron Job",
		Overview: "Cron Job Started",
		Data:     result,
		Image:    "https://apac-east1-i.wepayto.win/MD3/check_circle.png",
	})
	if err != nil {
		fmt.Println("Error posting to FCM:", err)
	}
}
