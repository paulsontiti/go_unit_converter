package main

import (
	"fmt"
	"log"
	"strings"
)

// Conversion functions
func metersToFeet(m float64) float64        { return m * 3.28084 }
func feetToMeters(f float64) float64        { return f / 3.28084 }
func kgToPounds(kg float64) float64         { return kg * 2.20462 }
func poundsToKg(lb float64) float64         { return lb / 2.20462 }
func celsiusToFahrenheit(c float64) float64 { return (c * 9 / 5) + 32 }
func fahrenheitToCelsius(f float64) float64 { return (f - 32) * 5 / 9 }

// Converter function
func convert(value float64, from, to string) (float64, error) {
	from = strings.ToLower(from)
	to = strings.ToLower(to)

	caseText := from + "->" + to

	switch caseText {
	case "meters->feet":
		return metersToFeet(value), nil
	case "feet->meters":
		return feetToMeters(value), nil
	case "kg->pounds":
		return kgToPounds(value), nil
	case "pounds->kg":
		return poundsToKg(value), nil
	case "celsius->fahrenheit":
		return celsiusToFahrenheit(value), nil
	case "fahrenheit->celsius":
		return fahrenheitToCelsius(value), nil
	default:
		return 0, fmt.Errorf("unsupported conversion: %s to %s", from, to)
	}
}

func main() {
	fmt.Println("=== Go Unit Converter ===")
	fmt.Println("Supported units: meters, feet, kg, pounds, celsius, fahrenheit")

	var value float64
	var from, to string

	fmt.Print("Enter value: ")
	_, err := fmt.Scanln(&value)
	if err != nil {
		log.Fatal("Invalid input value")
	}

	fmt.Print("From unit: ")
	fmt.Scanln(&from)

	fmt.Print("To unit: ")
	fmt.Scanln(&to)

	result, err := convert(value, from, to)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%.2f %s = %.2f %s\n", value, from, result, to)
}
