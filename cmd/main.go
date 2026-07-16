package main

import "fmt"

const appName = "AI Support Platform"
const appvVrision = 1.0

func main() {
	printBanner(appName, appvVrision)
}

func printBanner(appName string, appvVrision float64) {
	fmt.Println("Appliction started successfully....")
	fmt.Println("Appliction name is", appName)
	fmt.Println("Appliction version is", appvVrision)
}
