package assemble

import (
	instr "draco-sdk/instruction"
	"strconv"
	"strings"
	"unicode"

	"errors"
)

var ErrNotEnoughFields = errors.New("not enough fields for operation")
var ErrTooManyFields = errors.New("too many fields for operation")
var ErrUnknowNOOPeration = errors.New("unknown operation code")
var ErrUnknownRegister = errors.New("unknown register")
var ErrImmediateByteOutOfRange = errors.New("immediate value out of byte range [-128, 127]")
var ErrImmediateNibbleOutOfRange = errors.New("immediate value out of nibble range [0, 15]")

func parseInstruction(line string, lineNumber int) (instruction instr.Instruction, err error) {
	fields := strings.Fields(line)
	usedFields := 1

	useField := func(index int) {
		usedFields = max(usedFields, index+1)

		if index >= len(fields) && err == nil {
			err = ErrNotEnoughFields
			return
		}
	}

	parseReg := func(index int) (reg instr.Register) {
		useField(index)
		if err != nil {
			return
		}

		switch fields[index] {
		case "a":
			reg = instr.REG_A

		case "b":
			reg = instr.REG_B

		case "x":
			reg = instr.REG_X

		case "y":
			reg = instr.REG_Y

		default:
			err = ErrUnknownRegister
		}

		return
	}

	parseImmediateNumber := func(index int) (immediate int64) {
		useField(index)
		if err != nil {
			return
		}

		immediate, err = strconv.ParseInt(fields[index], 0, 8)
		return
	}

	parseImmediateNibble := func(index int) (immediate uint8) {
		number := parseImmediateNumber(index)

		if (number > 15 || number < 0) && err == nil {
			err = ErrImmediateNibbleOutOfRange
		}

		return uint8(number)
	}

	parseImmediateByte := func(index int) (immediate uint8) {
		useField(index)
		if err != nil {
			return
		}

		if unicode.IsLetter(rune(fields[index][0])) {
			var number int
			number, err = lableLocation(fields[index])
			immediate = uint8(number)
		} else {
			number := parseImmediateNumber(index)

			if (number > 127 || number < -128) && err == nil {
				err = ErrImmediateNibbleOutOfRange
			}
			immediate = uint8(number)
		}
		return
	}

	switch fields[0] {
	case "mov":
		instruction = instr.Instruction{OpCode: instr.MOV, FirstReg: parseReg(1), SecondReg: parseReg(2), LineNumber: lineNumber}

	case "neg":
		instruction = instr.Instruction{OpCode: instr.NEG, FirstReg: parseReg(1), SecondReg: parseReg(2), LineNumber: lineNumber}

	case "or":
		instruction = instr.Instruction{OpCode: instr.OR, FirstReg: parseReg(1), SecondReg: parseReg(2), LineNumber: lineNumber}

	case "and":
		instruction = instr.Instruction{OpCode: instr.AND, FirstReg: parseReg(1), SecondReg: parseReg(2), LineNumber: lineNumber}

	case "add":
		instruction = instr.Instruction{OpCode: instr.ADD, FirstReg: parseReg(1), SecondReg: parseReg(2), LineNumber: lineNumber}

	case "addc":
		instruction = instr.Instruction{OpCode: instr.ADDC, FirstReg: parseReg(1), SecondReg: parseReg(2), LineNumber: lineNumber}

	case "shl":
		instruction = instr.Instruction{OpCode: instr.SHL, FirstReg: parseReg(1), SecondReg: parseReg(2), LineNumber: lineNumber}

	case "shr":
		instruction = instr.Instruction{OpCode: instr.SHR, FirstReg: parseReg(1), SecondReg: parseReg(2), LineNumber: lineNumber}

	case "low":
		instruction = instr.Instruction{OpCode: instr.LOW, Immediate: parseImmediateNibble(1), LineNumber: lineNumber}

	case "high":
		instruction = instr.Instruction{OpCode: instr.HIGH, Immediate: parseImmediateNibble(1), LineNumber: lineNumber}

	case "read":
		instruction = instr.Instruction{OpCode: instr.READ, FirstReg: parseReg(1), SecondReg: parseReg(2), LineNumber: lineNumber}

	case "wrt":
		instruction = instr.Instruction{OpCode: instr.WRT, FirstReg: parseReg(2), SecondReg: parseReg(1), LineNumber: lineNumber}

	case "jp":
		instruction = instr.Instruction{OpCode: instr.JP, FirstReg: parseReg(1), LineNumber: lineNumber}

	case "jpgz":
		instruction = instr.Instruction{OpCode: instr.JPGZ, FirstReg: parseReg(1), SecondReg: parseReg(2), LineNumber: lineNumber}

	case "in":
		instruction =instr.Instruction{OpCode: instr.IN, FirstReg: parseReg(1), LineNumber: lineNumber}

	case "out":
		instruction = instr.Instruction{OpCode: instr.OUT, FirstReg: parseReg(1), LineNumber: lineNumber}

	case "set":
		instruction = instr.Instruction{OpCode: instr.SET, Immediate: parseImmediateByte(1), LineNumber: lineNumber}

	case "noop":
		instruction = instr.Instruction{OpCode: instr.NOOP, LineNumber: lineNumber}

	default:
		err = ErrUnknowNOOPeration
	}

	if usedFields < len(fields) {
		err = ErrTooManyFields
	}

	return
}