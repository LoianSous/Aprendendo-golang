package main

import (
    "testing"
)

func Somar(a, b int) int {
    return a + b
}

func BenchmarkSomar(b *testing.B) {
    for i := 0; i < b.N; i++ { 
        Somar(10, 20)
    }
}
