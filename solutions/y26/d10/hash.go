package main

import (
	"encoding/binary"
	"fmt"
	"strings"
)

func stringBuilderHash(vertices []vertex) string {
	var sb strings.Builder
	for _, vertex := range vertices {
		fmt.Fprintf(&sb, "%d,%d|", vertex.x, vertex.y)
	}
	return sb.String()
}

func byteHash(v []vertex) string {
	b := make([]byte, len(v)*16)

	for i, p := range v {
		binary.LittleEndian.PutUint64(b[i*16:], uint64(p.x))
		binary.LittleEndian.PutUint64(b[i*16+8:], uint64(p.y))
	}

	return string(b)
}

func byteHashUint8(v []vertex) string {
	b := make([]byte, len(v)*2)

	for i, p := range v {
		b[i*2] = uint8(p.x)
		b[i*2+1] = uint8(p.y)
	}

	return string(b)
}
