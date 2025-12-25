package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/arsheenali/codemode-sqlite-mcp/benchmark"
)

func main() {
	apiKey := flag.String("api-key", "", "Anthropic API key")
	mode := flag.String("mode", "simple", "Benchmark mode: simple, full, comparison, chinook")
	flag.Parse()

	if *apiKey == "" {
		*apiKey = os.Getenv("ANTHROPIC_API_KEY")
	}
	if *apiKey == "" {
		log.Fatal("API key required. Use --api-key or set ANTHROPIC_API_KEY")
	}

	var err error
	switch *mode {
	case "simple":
		err = benchmark.SimpleTest(*apiKey)
	case "full":
		err = benchmark.RunFullBenchmark(*apiKey)
	case "comparison":
		err = benchmark.RunComparison(*apiKey)
	case "chinook":
		err = benchmark.RunChinookBenchmark(*apiKey)
	default:
		log.Fatalf("Unknown mode: %s", *mode)
	}

	if err != nil {
		fmt.Printf("\nError: %v\n", err)
		os.Exit(1)
	}
}
