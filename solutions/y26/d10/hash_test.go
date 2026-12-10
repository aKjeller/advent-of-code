package main

import (
	"fmt"
	"testing"
)

func benchmark(b *testing.B, fn func([]vertex) string) {
	for _, n := range []int{1, 3, 5, 12} {
		vertices := benchmarkVertices(n)
		b.Run(fmt.Sprintf("len=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = fn(vertices)
			}
		})
	}
}

func benchmarkVertices(n int) []vertex {
	vertices := make([]vertex, n)
	for i := range vertices {
		vertices[i] = vertex{x: i * 7 % 31, y: i * 13 % 29}
	}
	return vertices
}

func BenchmarkHash(b *testing.B) {
	benchmark(b, stringBuilderHash)
}

func BenchmarkByteHash(b *testing.B) {
	benchmark(b, byteHash)
}

func BenchmarkByteHashUint8(b *testing.B) {
	benchmark(b, byteHashUint8)
}
