/**
 * @author Daren Ileleji
 * @version 1.0.0
 * @date 2025-12-09
 * @fileoverview This program will print out a right triangle counting pattern using nested loops
 */

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"strconv"
)

func main() {
	// Variables
	var rowString string = ""
	var rowNumber int = 0

	// Input
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("How many rows would you like to print? ")
	rowString, _ = reader.ReadString('\n')
	rowString = strings.TrimSpace(rowString)
	rowNumber, _ = strconv.Atoi(rowString)
	
	// Processing
	for rowCounter := 1; rowCounter <= rowNumber; rowCounter++ {
	var lineSpacing string = ""
	for coloumCounter := 1; coloumCounter <= rowCounter; coloumCounter++ {
	lineSpacing = lineSpacing + strconv.Itoa(coloumCounter)
	}
		fmt.Println(lineSpacing)
	}
	fmt.Println("\nDone.")
}
