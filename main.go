/*
 * Author Natnael Debesay
 * Version 1.0.0
 * Date 2025-11-11
 * This program calculates the average of three numbers.
 */

package main

import "fmt"

func main() {
	// initialize numbers as constants
	const NUMBER1 float64 = 56.9
	const NUMBER2 float64 = 89.7
	const NUMBER3 float64 = 90.2

	// INPUT - none

	// PROCESS
	// calculate the average
	average := (NUMBER1 + NUMBER2 + NUMBER3) / 3

	// OUTPUT
	// display the result
	fmt.Println("The average of", NUMBER1, "&", NUMBER2, "&", NUMBER3, "is", average)

	fmt.Println("\nDone.")
}
