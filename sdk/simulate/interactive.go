package simulate

import (
	"fmt"
	"strings"
)

const STEP_LIMIT = 1_000_000

func (sim *simulator) Interactive() {
	println("Running interactive simulator, type 'help' for help")

	for {
		var command string
		var argument int
		print("? ")
		n, _ := fmt.Scanf("%s %d", &command, &argument)

		if n == 1 {
			argument = -1
		}

		if sim.Command(command, argument) {
			break
		}
	}
}

func (sim *simulator) Command(command string, argument int) (exit bool) {
	switch strings.ToLower(command) {
	case "debug":
		println("--------------ROM---------------")
		sim.PrintRom(int(sim.pc)-2, int(sim.pc)+3)

		carryNum := 0
		if sim.carry {
			carryNum = 1
		}

		println("-----------Registers------------")
		fmt.Printf("A: %-4.1d  B: %-4.1d  X: %-4.1d  Y: %-4.1d\n", int8(sim.regs[0]), int8(sim.regs[1]), int8(sim.regs[2]), int8(sim.regs[3]))
		fmt.Printf("A: 0x%.2X  B: 0x%.2X  X: 0x%.2X  Y: 0x%.2X\n", sim.regs[0], sim.regs[1], sim.regs[2], sim.regs[3])
		fmt.Printf("PC: 0x%.2X  Line: %-3.1d  Carry: %.1d    Inputs: %d\n", sim.pc, sim.rom[sim.pc].LineNumber, carryNum, sim.input.Len())

	case "exit", "quit":
		return true

	case "help":
		println("debug  ----- Displays state of the processor")
		println("exit  ------ Exits interactive simulation")
		println("help  ------ Displays this message")
		println("input [N] -- Inputs key N to the keyboard")
		println("ram  ------- Displays the contents of RAM")
		println("rom  ------- Displays the contents of the program ROM")
		println("step  ------ Steps the simulation forward one clock")
		println("step [N]  -- Steps the simulation forward N clocks")
		println("stepTo [N] - Steps the simulation forward until line N")
		println("stepToTerm - Steps until something is printed to the terminal")
		println("term  ------ Displays the terminal output")

	case "input":
		if argument == -1 {
			println("Line number required")
			break
		}

		sim.input.PushBack(uint8(argument))

	case "ram":
		sim.PrintRam()

	case "rom", "program":
		sim.PrintRom(0, sim.programSize)

	case "step":
		leftProgram := false
		if argument != -1 {
			for range argument {
				sim.Step()
				leftProgram = leftProgram || (int(sim.pc) >= sim.programSize)
			}
			fmt.Printf("Ran %d steps\n", argument)
		} else {
			sim.Step()
			leftProgram = int(sim.pc) >= sim.programSize
			println("Stepped")
		}

		if int(sim.pc) >= sim.programSize {
			println("WARNING: pc has left the program")
		}

		sim.Command("debug", -1)

	case "stepto":
		if argument == -1 {
			println("Line number required")
			break
		}

		containsLine := false
		for _, instr := range sim.rom {
			if instr.LineNumber == argument {
				containsLine = true
				break
			}
		}

		if !containsLine {
			fmt.Printf("Program does not contain code at line %d\n", argument)
			break
		}

		escapedStartingPoint := false
		reachedEndPoint := false

		for i := range STEP_LIMIT {
			if sim.rom[sim.pc].LineNumber == argument {
				if escapedStartingPoint {
					fmt.Printf("Ran %d steps and reached line %d\n", i, argument)
					reachedEndPoint = true
					break
				}
			} else {
				escapedStartingPoint = true
			}

			sim.Step()
		}

		if !reachedEndPoint {
			fmt.Printf("Ran %d steps and gave up\n", STEP_LIMIT)
		}

		sim.Command("debug", -1)
		
		case "steptoterm", "steptoout":
		reachedEndPoint := false
		initalTermLength := len(sim.terminal)

		for i := range STEP_LIMIT {
			if len(sim.terminal) > initalTermLength {
				fmt.Printf("Ran %d steps and found new output%d\n", i, argument)
				reachedEndPoint = true
				break
			} 

			sim.Step()
		}

		if !reachedEndPoint {
			fmt.Printf("Ran %d steps and gave up\n", STEP_LIMIT)
		}

		sim.Command("debug", -1)

	case "term":
		println(sim.terminal)

	default:
		println("Unknown command, type 'help' for help")
	}

	return false
}

func (sim *simulator) PrintRam() {
	rowSize := 16
	for i := range 256 / rowSize {
		fmt.Printf("[0x%.2X]  ", i*rowSize)

		for j := range rowSize {
			data := sim.ram[i*rowSize+j]
			if j < rowSize-1 {
				if j%4 == 3 {
					fmt.Printf("%.2X   ", data)
				} else {
					fmt.Printf("%.2X ", data)
				}
			} else {
				fmt.Printf("%.2X\n", data)
			}
		}
	}
}

func (sim *simulator) PrintRom(start int, end int) {
	if start < 0 {
		start = 0
	}

	if end > sim.programSize {
		end = sim.programSize
	}

	for i := range end - start {
		romLine := sim.rom[start+i].LineNumberString()

		if uint8(start+i) == sim.pc {
			fmt.Printf("%-15.15s <== PC\n", romLine)
		} else {
			println(romLine)
		}
	}
}
