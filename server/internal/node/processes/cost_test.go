//go:build darwin || linux

package processes

import "testing"

func BenchmarkOneLookAtEveryProcess(b *testing.B) {
	for b.Loop() {
		if _, err := Look(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTheNumbersOfTheComputer(b *testing.B) {
	for b.Loop() {
		if _, err := ReadComputer(b.Context()); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTheLargestPrograms(b *testing.B) {
	for b.Loop() {
		if _, err := listRunning(); err != nil {
			b.Fatal(err)
		}
	}
}
