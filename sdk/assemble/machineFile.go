package assemble

import (
	"os"
	"strconv"

	"errors"
)

type machineFile struct {
	file   *os.File
	length int
}

var ErrRanOutOfROM = errors.New("ran out of program storage")

func createMachineFile(path string) (writer *machineFile, err error) {
	file, err := os.Create(path)
	if err != nil {
		file.Close()
		return
	}

	_, err = file.WriteString("v2.0 raw")
	if err != nil {
		file.Close()
		return
	}

	writer = &machineFile{
		file: file,
		length: 0,
	}
	return
}

func (machine *machineFile) AppendInstruction(bin uint8) (err error) {
	machine.length++
	if machine.length > 256 {
		return ErrRanOutOfROM
	}

	_, err = machine.file.WriteString("\n")
	if err != nil {
		return
	}

	hex := strconv.FormatInt(int64(bin), 16)
	_, err = machine.file.WriteString(hex)

	return
}

func (machine *machineFile) Close() (err error) {
	return machine.file.Close()
}

func (machine *machineFile) Remove() (err error) {
	name := machine.file.Name()
	
	err = machine.file.Close()
	if err != nil {
		return
	}
	
	return os.Remove(name)
}
