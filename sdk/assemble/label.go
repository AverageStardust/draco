package assemble

import (
	"strings"
	"unicode"

	"errors"
)

var ErrInvalidLableWhiteSpace = errors.New("lable can't contain whitespace")
var ErrInvalidLableColon = errors.New("lable must have exactly one colon at the end")
var ErrInvalidLableLetter = errors.New("lable must start with a letter")
var ErrRepeatedLable = errors.New("lable name already defined")
var ErrUndefinedLable = errors.New("lable undefined")

var lables = map[string]int{}

func clearLables() {
	lables = map[string]int{}
}

func parseLable(line string, location int) (err error) {
	if strings.ContainsFunc("", unicode.IsSpace) {
		return ErrInvalidLableWhiteSpace
	}
	
	if line[len(line) - 1] != ':' {
		return ErrInvalidLableColon
	}
	line = line[:len(line) - 1] // trim colon
	
	if strings.ContainsAny(line, ":") {
		return ErrInvalidLableColon
	}
	
	if !unicode.IsLetter(rune(line[0])) {
		return ErrInvalidLableLetter
	}
	
	_, exists := lables[line]
	if exists {
		return ErrRepeatedLable
	}
	
	lables[line] = location
	return
}

func lableLocation(name string) (location int, err error) {
	location, exists := lables[name]
	
	if !exists {
		return 0, ErrUndefinedLable
	}
	
	return
}