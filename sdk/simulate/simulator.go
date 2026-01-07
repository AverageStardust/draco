package simulate

import (
	"container/list"
	"errors"

	instr "draco-sdk/instruction"
)

var ErrRanOutOfROM = errors.New("ran out of program storage in simulator")

type simulator struct {
	rom      [256]instr.Instruction
	ram      [256]uint8
	regs     [4]uint8
	carry    bool
	pc       uint8
	input    list.List
	terminal string
	programSize int
}

func CreateSimulator(instructions []instr.Instruction) (sim simulator, err error) {
	if len(instructions) > 256 {
		err = ErrRanOutOfROM
		return
	}
	
	sim = simulator{
		programSize: len(instructions),
	}

	for i, instruction := range instructions {
		sim.rom[i] = instruction
	}

	return
}

func (sim *simulator) Step() {
	instruction := sim.rom[sim.pc]

	switch instruction.OpCode {
	case instr.MOV:
		sim.regs[instruction.FirstReg] = sim.regs[instruction.SecondReg]
		sim.pc++

	case instr.NEG:
		sim.regs[instruction.FirstReg] = uint8(-int8(sim.regs[instruction.SecondReg]))
		sim.pc++

	case instr.OR:
		sim.regs[instruction.FirstReg] |= sim.regs[instruction.SecondReg]
		sim.pc++

	case instr.AND:
		sim.regs[instruction.FirstReg] &= sim.regs[instruction.SecondReg]
		sim.pc++

	case instr.ADD:
		sum := uint16(sim.regs[instruction.FirstReg]) + uint16(sim.regs[instruction.SecondReg])

		sim.carry = sum > 255
		sim.regs[instruction.FirstReg] = uint8(sum)
		sim.pc++

	case instr.ADDC:
		sum := uint16(sim.regs[instruction.FirstReg]) + uint16(sim.regs[instruction.SecondReg])
		if sim.carry {
			sum += 1
		}

		sim.carry = sum > 255
		sim.regs[instruction.FirstReg] = uint8(sum)
		sim.pc++

	case instr.SHL:
		sim.carry = (sim.regs[instruction.SecondReg] & 0x80) != 0
		sim.regs[instruction.FirstReg] = sim.regs[instruction.SecondReg] << 1
		sim.pc++

	case instr.SHR:
		sim.carry = (sim.regs[instruction.SecondReg] & 0x01) != 0
		sim.regs[instruction.FirstReg] = sim.regs[instruction.SecondReg] >> 1
		sim.pc++

	case instr.LOW:
		sim.regs[0] = (sim.regs[0] & 0xF0) | instruction.Immediate
		sim.pc++

	case instr.HIGH:
		sim.regs[0] = (sim.regs[0] & 0x0F) | (instruction.Immediate << 4)
		sim.pc++

	case instr.READ:
		sim.regs[instruction.FirstReg] = sim.ram[sim.regs[instruction.SecondReg]]
		sim.pc++

	case instr.WRT:
		sim.ram[sim.regs[instruction.SecondReg]] = sim.regs[instruction.FirstReg]
		sim.pc++

	case instr.JP:
		temp := sim.pc + 1
		sim.pc = sim.regs[instruction.FirstReg]
		sim.regs[instruction.FirstReg] = temp

	case instr.JPGZ:
		if int8(sim.regs[instruction.SecondReg]) > 0 {
			temp := sim.pc + 1
			sim.pc = sim.regs[instruction.FirstReg]
			sim.regs[instruction.FirstReg] = temp
		} else {
			sim.pc++
		}

	case instr.IN:
		elm := sim.input.Front()

		if elm != nil {
			sim.regs[instruction.FirstReg] = elm.Value.(uint8)
			sim.input.Remove(elm)
		} else {
			sim.regs[instruction.FirstReg] = 0
		}
		sim.pc++

	case instr.OUT:
		sim.terminal += string(sim.regs[instruction.FirstReg] & 0x7F)
		sim.pc++

	default:
		panic("unreachable")
	}
}
