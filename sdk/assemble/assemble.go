package assemble

import (
	"draco-sdk/instruction"
	"fmt"
	"slices"
)

func AssembleToFile(assemblyPath string, machinePath string) (err error) {
	assembly, err := openAssemblyFile(assemblyPath)
	if err != nil {
		return
	}
	defer assembly.Close()

	defer clearLables()
	err = assembleLables(assembly)
	if err != nil {
		return
	}
	
	machine, err := createMachineFile(machinePath)
	if err != nil {
		return
	}
	defer func() {
		recoveredErr := recover()
		if recoveredErr != nil {
			err = fmt.Errorf("%v", recoveredErr)
		}

		if err != nil {
			machine.Remove()
		} else {
			machine.Close()
		}
	}()
	
	for lineNumber, line := range assembly.Lines() {
		if line[len(line)-1] != ':' {
			var instr instruction.Instruction
			instr, err = parseInstruction(line, lineNumber)
			if err != nil {
				err = fmt.Errorf("line %d: %w", lineNumber, err)
				return
			}

			bins := instr.Bin()
			for _, bin := range bins {
				machine.AppendInstruction(bin)
			}
		}
	}
	
	if err == nil {
		fmt.Printf("Successfully assembled to %d instructions\n", machine.length)
	}

	return
}

func AssembleToArray(assemblyPath string) (instrs []instruction.Instruction, err error) {
	assembly, err := openAssemblyFile(assemblyPath)
	if err != nil {
		return
	}
	defer assembly.Close()
	
	defer clearLables()
	err = assembleLables(assembly)
	if err != nil {
		return
	}
	
	for lineNumber, line := range assembly.Lines() {
		if line[len(line)-1] != ':' {
			var instr instruction.Instruction
			instr, err = parseInstruction(line, lineNumber)
			if err != nil {
				err = fmt.Errorf("line %d: %w", lineNumber, err)
				return
			}

			instr.MachineInstructions()
			instrs = slices.Concat(instrs, instr.MachineInstructions())
		}
	}
	
	if err == nil {
		fmt.Printf("Successfully assembled to %d instructions\n", len(instrs))
	}
	
	return
}

func assembleLables(assembly *assemblyFile) (err error) {
	currentLength := 0
	for lineNumber, line := range assembly.Lines() {
		if line[len(line)-1] == ':' {
			err = parseLable(line, currentLength)
			if err != nil {
				return fmt.Errorf("line %d: %w", lineNumber, err)
			}
		} else {
			instr, _ := parseInstruction(line, lineNumber)
			currentLength += instr.Size()
		}
	}

	return
}
