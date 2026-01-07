package main

import (
	"draco-sdk/assemble"
	"draco-sdk/simulate"
	"flag"
	"log"
)

func main() {
	inputPath := flag.String("i", "source.dra", "path to read assembly code")
	outputPath := flag.String("o", "program.hex", "path to save machine code")
	simulateFlag := flag.Bool("s", false, "set to simulate instead of emiting machine code")
	flag.Parse()

	if *simulateFlag {
		instructions, err := assemble.AssembleToArray(*inputPath)
		if err != nil {
			log.Fatal(err)
		}
		
		sim, err := simulate.CreateSimulator(instructions)
		if err != nil {
			log.Fatal(err)
		}
		
		sim.Interactive()
	} else {
		err := assemble.AssembleToFile(*inputPath, *outputPath)
		if err != nil {
			log.Fatal(err)
		}
	}
}
