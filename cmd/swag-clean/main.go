package main

import (
	"fmt"
	"log"
	"os"

	"github.com/timothy-mayweather/swag-clean/internal"
	"gopkg.in/yaml.v3"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <input_file> <output_file>")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	cleaner := &internal.SwaggerCleaner{
		NameMap:    make(map[string]string),
		TakenNames: make(map[string]string),
	}

	// 1. Load File
	data, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	var swagger map[string]interface{}
	if err := yaml.Unmarshal(data, &swagger); err != nil {
		log.Fatalf("Error unmarshaling: %v", err)
	}

	// 2. Process Components (Schemas and RequestBodies)
	cleaner.ProcessSection(swagger, "schemas")
	cleaner.ProcessSection(swagger, "requestBodies")

	// 3. Globally update all $ref occurrences
	cleaner.UpdateAllRefs(swagger)

	// 4. Save Output
	output, err := yaml.Marshal(swagger)
	if err != nil {
		log.Fatalf("Error marshaling: %v", err)
	}

	if err := os.WriteFile(outputFile, output, 0644); err != nil {
		log.Fatalf("Error writing file: %v", err)
	}
	fmt.Println("✨ Cleaned Swagger saved to clean-swagger.yaml")
}
