package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Car struct {
	Number string
	Color  string
}

type ParkingLot struct {
	Capacity int
	Slots    []*Car
}

var parking *ParkingLot

func createParkingLot(size int) {
	parking = &ParkingLot{
		Capacity: size,
		Slots:    make([]*Car, size),
	}
}

func isCarAlreadyParked(carNumber string) bool {
	for _, car := range parking.Slots {
		if car != nil && car.Number == carNumber {
			return true
		}
	}
	return false
}

func park(carNumber string) {
	if parking == nil {
		fmt.Println("Parking lot not created")
		return
	}

	if isCarAlreadyParked(carNumber) {
		fmt.Println("Car already parked")
		return
	}

	for i := 0; i < parking.Capacity; i++ {
		if parking.Slots[i] == nil {
			parking.Slots[i] = &Car{Number: carNumber}
			fmt.Printf("Allocated slot number: %d\n", i+1)
			return
		}
	}
	fmt.Println("Sorry, parking lot is full")
}

func leave(carNumber string, hours int) {
	if parking == nil {
		fmt.Println("Parking lot not created")
		return
	}

	for i := 0; i < parking.Capacity; i++ {
		car := parking.Slots[i]
		if car != nil && car.Number == carNumber {
			charge := 10
			if hours > 2 {
				charge += (hours - 2) * 10
			}

			parking.Slots[i] = nil
			fmt.Printf("Registration number %s with Slot Number %d is free with Charge $%d\n",
				carNumber, i+1, charge)
			return
		}
	}

	fmt.Printf("Registration number %s not found\n", carNumber)
}

func status() {
	if parking == nil {
		fmt.Println("Parking lot not created")
		return
	}

	fmt.Println("Slot No. Registration No.")
	for i := 0; i < parking.Capacity; i++ {
		if parking.Slots[i] != nil {
			fmt.Printf("%d %s\n", i+1, parking.Slots[i].Number)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide input file")
		return
	}

	filePath := os.Args[1]
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Split(line, " ")
		command := parts[0]

		switch command {

		case "create_parking_lot":
			if len(parts) != 2 {
				fmt.Println("Invalid input for create_parking_lot")
				continue
			}
			size, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Invalid parking lot size")
				continue
			}
			createParkingLot(size)

		case "park":
			if len(parts) != 2 {
				fmt.Println("Invalid input for park")
				continue
			}
			park(parts[1])

		case "leave":
			if len(parts) != 3 {
				fmt.Println("Invalid input for leave")
				continue
			}
			hours, err := strconv.Atoi(parts[2])
			if err != nil {
				fmt.Println("Invalid hours")
				continue
			}
			leave(parts[1], hours)

		case "status", "Status":
			status()

		default:
			fmt.Println("Invalid command:", command)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}
}
