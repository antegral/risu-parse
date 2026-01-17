package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/antegral/risu-parser/pkg/parser"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: test <file>")
		os.Exit(1)
	}

	filepath := os.Args[1]

	result, err := parser.ParseFile(filepath, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("File: %s\n", result.Filename)
	fmt.Printf("Format: %s\n", result.Format)
	fmt.Printf("Description: %s\n\n", result.GetFormatDescription())

	// Print raw data as JSON
	if result.RawData != nil {
		jsonData, err := json.MarshalIndent(result.RawData, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error marshaling: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Parsed Data:")
		fmt.Println(string(jsonData))
	}

	// Print specific fields based on format
	fmt.Println("\n--- Specific Fields ---")

	if result.Card != nil {
		fmt.Printf("Character Name: %s\n", result.Card.Name)
		fmt.Printf("Creator: %s\n", result.Card.Creator)
		fmt.Printf("First Message: %.100s...\n", result.Card.FirstMessage)
	}

	if result.Preset != nil {
		fmt.Printf("Preset Name: %s\n", result.Preset.Name)
		fmt.Printf("API Type: %s\n", result.Preset.APIType)
		fmt.Printf("Model: %s\n", result.Preset.AIModel)
		fmt.Printf("Temperature: %d\n", result.Preset.Temperature)
	}

	if result.Module != nil {
		fmt.Printf("Module Name: %s\n", result.Module.Name)
		fmt.Printf("Lorebook Entries: %d\n", len(result.Module.Lorebook))
		fmt.Printf("Regex Scripts: %d\n", len(result.Module.Regex))
		fmt.Printf("Trigger Scripts: %d\n", len(result.Module.Trigger))
	}
}
