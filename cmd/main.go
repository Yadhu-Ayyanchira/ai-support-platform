package main

import "fmt"

const (
	appName    = "AI Support Platform"
	appVersion = "v0.1.0"
)

func main() {
	printBanner()
}

func printBanner() {
	fmt.Println("Application started successfully....")
	fmt.Println("Application name is", appName)
	fmt.Println("Application version is", appVersion)
}
