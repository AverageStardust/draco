package assemble

import (
	"bufio"
	"io"
	"iter"
	"os"
	"strings"
)

type assemblyFile struct {
	file   *os.File
	reader *bufio.Reader
	lineNumber int
}

func openAssemblyFile(path string) (writer *assemblyFile, err error) {
	file, err := os.Open(path)
	if err != nil {
		file.Close()
		return
	}

	writer = &assemblyFile{
		file: file,
		reader: bufio.NewReader(file),
	}
	return
}

func (assembly *assemblyFile) Lines() (lines iter.Seq2[int, string]) {
	return func(yield func (int, string) bool) {
		for {
			line, err := assembly.Line()
			
			if err == io.EOF {
				break
			} else if err != nil {
				panic(err)
			}
			
			if !yield(assembly.lineNumber, line) {
				break
			}
		}
		
		assembly.Rewind()
	}
}

func (assembly *assemblyFile) Line() (line string, err error) {
	for len(line) == 0 {
		line, err = 	assembly.reader.ReadString('\n')
		if err == io.EOF && len(line) > 0 {
			err = nil
		}
		if err != nil {
			return
		}
		assembly.lineNumber ++
		
		// discard comments
		commentStart := strings.Index(line, "#")
		if commentStart != -1 {
			line = line[:commentStart]
		}
		
		line = strings.TrimSpace(line)
	}
	
	// make everything case insenative
	line = strings.ToLower(line)
	return
}

func (assembly *assemblyFile) Rewind() (err error) {
	_, err = assembly.file.Seek(0, io.SeekStart)
	assembly.lineNumber = 0
	return
}

func (assembly *assemblyFile) Close() (err error) {
	return assembly.file.Close()
}
