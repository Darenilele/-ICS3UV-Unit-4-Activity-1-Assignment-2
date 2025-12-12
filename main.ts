/**
 * @author Daren Ileleji
 * @version 1.0.0
 * @date 2025-12-09
 * @fileoverview This program will print out a right traingle counting pattern using nested loops
 */

// Variables 
let rowString: string = "";
let rowNumber: number = 0;

// Input
rowString = prompt("How many rows would you like to print?") || "0";
rowNumber = parseInt(rowString);

// Processing
for (let rowCounter = 1; rowCounter <= rowNumber; rowCounter++) {
let lineSpacing: string = "";

for (let coloumCounter = 1; coloumCounter <= rowCounter; coloumCounter++) {
lineSpacing = lineSpacing + coloumCounter;
}

console.log(lineSpacing)
}

console.log("\nDone.")