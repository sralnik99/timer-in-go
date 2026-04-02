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
	if strings.ToLower(choice) == "yes" || strings.ToLower(choice) == "y" {
		fmt.Println("timer started!")

		for {
			if timer.seconds == 60 {
				timer.minutes++
				break
			}
			duration := time.Second

			time.Sleep(duration)

			timer.seconds++
			fmt.Println("Seconds: ", timer.seconds)
		}

		timer.seconds = 0

		for {
			if timer.minutes == 60 {
				break
			}
			durationSeconds := time.Second

			time.Sleep(durationSeconds)

			timer.seconds++
			if timer.seconds == 60 {
				timer.seconds = 0
				timer.minutes++
			}

			fmt.Println("Minutes: ", timer.minutes, "Seconds: ", timer.seconds)
		}

		for {
			durationSeconds := time.Second

			time.Sleep(durationSeconds)

			timer.seconds++
			if timer.seconds == 60 {
				timer.seconds = 0
				timer.minutes++
			}

			if timer.minutes == 60 {
				timer.minutes = 0
				timer.hours++
			}

			fmt.Printf("Hours: %d, Minutes: %d, Seconds: %d\n", timer.hours, timer.minutes, timer.seconds)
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
