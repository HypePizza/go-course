package main

import (
	"fmt"
	"testing"
)

// Не позволяет компилятору устранить результат вычислений.
var allocationSink []int

func TestBuildGrowing(t *testing.T) {
	checkBuilder(t, buildGrowing)
}

func TestBuildPreallocated(t *testing.T) {
	checkBuilder(t, buildPreallocated)
}

func checkBuilder(t *testing.T, build func(int) []int) {
	t.Helper()

	for _, n := range []int{0, 1, 10, 1000} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			result := build(n)

			if len(result) != n {
				t.Fatalf("len = %d, want %d", len(result), n)
			}

			for i, value := range result {
				if value != i {
					t.Errorf("result[%d] = %d, want %d",
						i, value, i)
				}
			}
		})
	}
}

func TestAllocations(t *testing.T) {
	for _, n := range []int{1, 10, 1000} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			growing := testing.AllocsPerRun(100, func() {
				allocationSink = buildGrowing(n)
			})

			preallocated := testing.AllocsPerRun(100, func() {
				allocationSink = buildPreallocated(n)
			})

			t.Logf("Growing:      %.2f allocs/op", growing)
			t.Logf("Preallocated: %.2f allocs/op", preallocated)

			if preallocated > growing {
				t.Error("Preallocated uses more allocations")
			}

			if n >= 10 && preallocated >= growing {
				t.Error("Expected fewer allocations")
			}

			if preallocated > 1 {
				t.Error("Expected at most one allocation")
			}
		})
	}
}
