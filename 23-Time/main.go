// The time package provides functions to work with dates, times, durations,
// formatting, parsing, sleeping, and measuring execution time.
// Remember this magic date: 2006-01-02 15:04:05
package main

import (
	"fmt"
	"time"
)

func main() {

	// ==========================================
	// 1. Current Time
	// ==========================================
	now := time.Now()

	fmt.Println("Current Time :", now)

	// ==========================================
	// 2. Format Time
	// ==========================================
	fmt.Println("\nFormatted Date :", now.Format("2006-01-02"))
	fmt.Println("Formatted Time :", now.Format("15:04:05"))
	fmt.Println("Readable Time  :", now.Format("02 Jan 2006 03:04 PM"))

	// ==========================================
	// 3. Add Time
	// ==========================================
	future := now.Add(24 * time.Hour) // Add 24 hours

	fmt.Println("\nTomorrow :", future.Format("2006-01-02 15:04:05"))

	// ==========================================
	// 4. Compare Time
	// ==========================================
	fmt.Println("\nIs future after now? ", future.After(now))
	fmt.Println("Is now before future?", now.Before(future))

	// ==========================================
	// 5. Parse String into Time
	// ==========================================
	date := "2026-12-31"

	parsedTime, err := time.Parse("2006-01-02", date)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("\nParsed Time :", parsedTime)

	// ==========================================
	// 6. Measure Execution Time
	// ==========================================
	start := time.Now()

	// Simulate some work
	time.Sleep(2 * time.Second)

	elapsed := time.Since(start)

	fmt.Println("\nExecution Time :", elapsed)

	// ==========================================
	// 7. Sleep
	// ==========================================
	fmt.Println("\nWaiting for 3 seconds...")

	time.Sleep(3 * time.Second)

	fmt.Println("Done!")

}
