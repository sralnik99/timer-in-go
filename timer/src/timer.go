package main

import (
	"fmt"
	"strings"
	"time"
)

type Timer struct {
	seconds int
	minutes int
	hours   int
}

var timer = Timer{
	seconds: 0,
	minutes: 0,
	hours:   0,
}

func start_timer(choice string) {
	if strings.ToLower(choice) == "yes" {
		fmt.Println("timer started!")

		for {
			duration := time.Second

			time.Sleep(duration)

			timer.seconds++
			fmt.Println("seconds: ", timer.seconds)
		}
	} else {
		fmt.Println("ok")
	}
}

func main() {
	fmt.Println("Welcome to my timer!")

	fmt.Println("Start timer?(print yes or no)")
	choice := ""
	fmt.Scanf("%s", &choice)

	start_timer(choice)
}
