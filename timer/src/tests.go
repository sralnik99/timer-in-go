// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"runtime"
// 	"time"
// )

// func main() {
// 	quit := make(chan bool)

// 	scanner := bufio.NewScanner(os.Stdin)
// 	for scanner.Scan() {
// 		fmt.Println(scanner.Text())
// 		fmt.Println("-----------------")
// 		fmt.Println("Go routine running :", runtime.NumGoroutine())
// 		go func() {
// 			select {
// 			case <-quit:
// 				return
// 			default:
// 				fmt.Println("Text received and changed")
// 				fmt.Println("-----------------")
// 				for {
// 					timer := time.NewTimer(time.Second * 1)
// 					<-timer.C
// 					fmt.Println(scanner.Text())
// 				}
// 			}

// 			fmt.Println("Routine closed")
// 		}()

// 	}
// 	if scanner.Err() != nil {
// 		quit <- false
// 	}
// }
