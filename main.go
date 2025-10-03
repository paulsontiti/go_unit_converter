package main

import (
	"flag"
	"fmt"
	"log"
	"sort"
	"strings"
)

// Unit aliases map
var aliases = map[string]string{
	// Length
	"m":      "meters",
	"meter":  "meters",
	"meters": "meters",
	"ft":     "feet",
	"foot":   "feet",
	"feet":   "feet",

	// Weight
	"kg":        "kg",
	"kilogram":  "kg",
	"kilograms": "kg",
	"lb":        "pounds",
	"lbs":       "pounds",
	"pound":     "pounds",
	"pounds":    "pounds",

	// Temperature
	"c":          "celsius",
	"celsius":    "celsius",
	"f":          "fahrenheit",
	"fahrenheit": "fahrenheit",

	// Time
	"h":       "hours",
	"hr":      "hours",
	"hrs":     "hours",
	"hour":    "hours",
	"hours":   "hours",
	"min":     "minutes",
	"mins":    "minutes",
	"minute":  "minutes",
	"minutes": "minutes",

	// Speed
	"kmh": "kmh",
	"kph": "kmh",
	"mph": "mph",

	// Storage
	"mb":        "mb",
	"megabyte":  "mb",
	"megabytes": "mb",
	"gb":        "gb",
	"gigabyte":  "gb",
	"gigabytes": "gb",
}

// Normalize user input
func normalize(unit string) string {
	unit = strings.ToLower(unit)
	if standard, ok := aliases[unit]; ok {
		return standard
	}
	return unit // fallback if not found
}

// Conversion functions
// Length
func metersToFeet(m float64) float64 { return m * 3.28084 }
func feetToMeters(f float64) float64 { return f / 3.28084 }

// Weight
func kgToPounds(kg float64) float64 { return kg * 2.20462 }
func poundsToKg(lb float64) float64 { return lb / 2.20462 }

// Temperature
func celsiusToFahrenheit(c float64) float64 { return (c * 9 / 5) + 32 }
func fahrenheitToCelsius(f float64) float64 { return (f - 32) * 5 / 9 }

// Time
func hoursToMinutes(h float64) float64 { return h * 60 }
func minutesToHours(m float64) float64 { return m / 60 }

// Speed
func kmhToMph(kmh float64) float64 { return kmh * 0.621371 }
func mphToKmh(mph float64) float64 { return mph / 0.621371 }

// Storage
func mbToGb(mb float64) float64 { return mb / 1024 }
func gbToMb(gb float64) float64 { return gb * 1024 }

// Converter function
func convert(value float64, from, to string) (float64, error) {
	from = normalize(from)
	to = normalize(to)

	switch from + "->" + to {
	// Length
	case "meters->feet":
		return metersToFeet(value), nil
	case "feet->meters":
		return feetToMeters(value), nil

	// Weight
	case "kg->pounds":
		return kgToPounds(value), nil
	case "pounds->kg":
		return poundsToKg(value), nil

	// Temperature
	case "celsius->fahrenheit":
		return celsiusToFahrenheit(value), nil
	case "fahrenheit->celsius":
		return fahrenheitToCelsius(value), nil

	// Time
	case "hours->minutes":
		return hoursToMinutes(value), nil
	case "minutes->hours":
		return minutesToHours(value), nil

	// Speed
	case "kmh->mph":
		return kmhToMph(value), nil
	case "mph->kmh":
		return mphToKmh(value), nil

	// Storage
	case "mb->gb":
		return mbToGb(value), nil
	case "gb->mb":
		return gbToMb(value), nil

	default:
		return 0, fmt.Errorf("unsupported conversion: %s to %s", from, to)
	}
}

// Show all supported units
func showUnits() {
	fmt.Println("=== Supported Units & Aliases ===")
	categories := map[string][]string{}

	for alias, std := range aliases {
		categories[std] = append(categories[std], alias)
	}

	// Sort keys
	var keys []string
	for k := range categories {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, unit := range keys {
		fmt.Printf("%-10s → %s\n", unit, strings.Join(categories[unit], ", "))
	}
}

func main() {
	// Define CLI flags
	value := flag.Float64("value", 0, "numeric value to convert")
	from := flag.String("from", "", "unit to convert from")
	to := flag.String("to", "", "unit to convert to")
	list := flag.Bool("list", false, "show all supported units and aliases")

	flag.Parse()

	// If user wants list, show and exit
	if *list {
		showUnits()
		return
	}

	if *from == "" || *to == "" {
		log.Fatal("You must provide both -from and -to units (or use -list to see options)")
	}

	result, err := convert(*value, *from, *to)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%.2f %s = %.2f %s\n", *value, normalize(*from), result, normalize(*to))
}
