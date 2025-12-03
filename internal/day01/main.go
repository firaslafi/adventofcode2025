package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// type Direction string

// const (
// 	Left Direction = "L"
// 	Right Direction = "R"
// )

type dial struct {
	currentValue      int
	direction         string
	moves             int
	appearancesOfZero int
}

func main() {
	myDial := &dial{currentValue: 50}

	// Open the file
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		myDial.direction = string(line[0])
		moveStr := string(line[1:])
		if myDial.moves, err = strconv.Atoi(moveStr); err != nil {
			panic(err)
		}
		// apply adding logic
		myDial.operateMove(myDial.direction, myDial.moves)
		fmt.Printf("The dial is pointing at %d\n", myDial.currentValue)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error reading file:%v\n", err)
	}
	fmt.Printf("Solution = %d\n", myDial.appearancesOfZero)
}

// func (d *dial) assignDirection(input string) {

// }

//  Part 2 version
func (d *dial) operateMove(direction string, moves int) {
    for i := 0; i < moves; i++ {
        if direction == "R" {
            d.currentValue = (d.currentValue + 1) % 100
        } else {
            d.currentValue = (d.currentValue - 1 + 100) % 100
        }

        if d.currentValue == 0 {
            d.appearancesOfZero++
        }
    }
}

// Part 1 version
// func (d *dial) operateMove(direction string, moves int) {
// 	if direction == "R" {
// 		d.currentValue = (d.currentValue + moves) % 100

// 	} else {
// 		d.currentValue = (d.currentValue - moves + 100) % 100

// 	}
// 	if d.currentValue == 0 {
// 		d.appearancesOfZero++
// 	}

// }

