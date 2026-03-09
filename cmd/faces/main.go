package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

type Entry struct {
	A    uint32
	B    uint32
	C    uint32
	Name string
}

func main() {

	idx, _ := os.ReadFile("faces.idx")
	dat, _ := os.Open("faces.dat")

	r := bytes.NewReader(idx)

	for {
		buf := make([]byte, 4)
		if _, err := r.Read(buf); err != nil {
			break
		}

		if string(buf) != "PKZP" {
			continue
		}

		var a, b, c uint32
		binary.Read(r, binary.LittleEndian, &a)
		binary.Read(r, binary.LittleEndian, &b)
		binary.Read(r, binary.LittleEndian, &c)

		nameBytes := make([]byte, 32)
		r.Read(nameBytes)

		name := string(bytes.Trim(nameBytes, "\x00"))

		offset := int64(a - 2265)
		size := int64(c)

		out, _ := os.Create(name)

		dat.Seek(offset, 0)
		io.CopyN(out, dat, size)

		fmt.Println("extracted", name)
	}
}
