package instruction

import "fmt"

type Operation uint8

const (
	MOV Operation = iota
	NEG
	OR
	AND
	ADD
	ADDC
	SHL
	SHR
	LOW
	HIGH
	READ
	WRT
	JP
	JPGZ
	IN
	OUT

	SET
	NOOP
)

type Register uint8

const (
	REG_A Register = iota
	REG_B
	REG_X
	REG_Y
)

type Instruction struct {
	OpCode     Operation
	FirstReg   Register
	SecondReg  Register
	Immediate  uint8
	LineNumber int
}

func (instr Instruction) Bin() (bins []uint8) {
	machineInstrs := instr.MachineInstructions()
	for _, machineInstr := range machineInstrs {
		bins = append(bins, machineInstr.machineBin())
	}

	return
}

func (instr Instruction) MachineInstructions() (instrs []Instruction) {
	switch instr.OpCode {
	case MOV, NEG, OR, AND, ADD, ADDC, SHL, SHR, LOW, HIGH, READ, WRT, JP, JPGZ, IN, OUT:
		return []Instruction{instr}
	case SET:
		return []Instruction{
			{LOW, 0, 0, instr.Immediate & 0x0f, instr.LineNumber},
			{HIGH, 0, 0, (instr.Immediate & 0xf0) >> 4, instr.LineNumber},
		}
	case NOOP:
		return []Instruction{
			{MOV, REG_A, REG_A, 0, instr.LineNumber},
		}
	default:
		panic("unreachable")
	}
}

func (instr Instruction) machineBin() (bin uint8) {
	switch instr.OpCode {
	case MOV:
		return uint8(0x00 | instr.FirstReg<<2 | instr.SecondReg)

	case NEG:
		return uint8(0x10 | instr.FirstReg<<2 | instr.SecondReg)

	case OR:
		return uint8(0x20 | instr.FirstReg<<2 | instr.SecondReg)

	case AND:
		return uint8(0x30 | instr.FirstReg<<2 | instr.SecondReg)

	case ADD:
		return uint8(0x40 | instr.FirstReg<<2 | instr.SecondReg)

	case ADDC:
		return uint8(0x50 | instr.FirstReg<<2 | instr.SecondReg)

	case SHL:
		return uint8(0x60 | instr.FirstReg<<2 | instr.SecondReg)

	case SHR:
		return uint8(0x70 | instr.FirstReg<<2 | instr.SecondReg)

	case LOW:
		return uint8(0x80 | instr.Immediate)

	case HIGH:
		return uint8(0x90 | instr.Immediate)

	case READ:
		return uint8(0xA0 | instr.FirstReg<<2 | instr.SecondReg)

	case WRT:
		return uint8(0xB0 | instr.FirstReg<<2 | instr.SecondReg)

	case JP:
		return uint8(0xC0 | instr.FirstReg<<2)

	case JPGZ:
		return uint8(0xD0 | instr.FirstReg<<2 | instr.SecondReg)

	case IN:
		return uint8(0xE0 | instr.FirstReg<<2)

	case OUT:
		return uint8(0xF0 | instr.FirstReg<<2)

	default:
		panic("unreachable")
	}
}

func (instr Instruction) LineNumberString() (str string) {
	return fmt.Sprintf("%3.1d  %s", instr.LineNumber, instr.String())
}

func (instr Instruction) String() (str string) {
	switch instr.OpCode {
	case MOV:
		return fmt.Sprintf("MOV %s %s", instr.FirstReg.String(), instr.SecondReg.String())

	case NEG:
		return fmt.Sprintf("NEG %s %s", instr.FirstReg.String(), instr.SecondReg.String())

	case OR:
		return fmt.Sprintf("OR %s %s", instr.FirstReg.String(), instr.SecondReg.String())

	case AND:
		return fmt.Sprintf("AND %s %s", instr.FirstReg.String(), instr.SecondReg.String())

	case ADD:
		return fmt.Sprintf("ADD %s %s", instr.FirstReg.String(), instr.SecondReg.String())

	case ADDC:
		return fmt.Sprintf("ADDC %s %s", instr.FirstReg.String(), instr.SecondReg.String())

	case SHL:
		return fmt.Sprintf("SHL %s %s", instr.FirstReg.String(), instr.SecondReg.String())

	case SHR:
		return fmt.Sprintf("SHR %s %s", instr.FirstReg.String(), instr.SecondReg.String())

	case LOW:
		return fmt.Sprintf("LOW 0x%X", instr.Immediate)

	case HIGH:
		return fmt.Sprintf("HIGH 0x%X", instr.Immediate)

	case READ:
		return fmt.Sprintf("READ %s %s", instr.FirstReg.String(), instr.SecondReg.String())

	case WRT:
		return fmt.Sprintf("WRT %s %s", instr.SecondReg.String(), instr.FirstReg.String())

	case JP:
		return fmt.Sprintf("JP %s", instr.FirstReg.String())

	case JPGZ:
		return fmt.Sprintf("JPGZ %s %s", instr.FirstReg.String(), instr.SecondReg.String())

	case IN:
		return fmt.Sprintf("IN %s", instr.FirstReg.String())

	case OUT:
		return fmt.Sprintf("OUT %s", instr.FirstReg.String())

	default:
		panic("unreachable")
	}
}

func (instr Instruction) Size() (instructions int) {
	switch instr.OpCode {
	case MOV, NEG, OR, AND, ADD, ADDC, SHL, SHR, LOW, HIGH, READ, WRT, JP, JPGZ, IN, OUT, NOOP:
		return 1
	case SET:
		return 2
	default:
		panic("unreachable")
	}
}

func (reg Register) String() (str string) {
	switch reg {
	case REG_A:
		return "A"

	case REG_B:
		return "B"

	case REG_X:
		return "X"

	case REG_Y:
		return "Y"
	default:
		panic("unreachable")
	}
}
