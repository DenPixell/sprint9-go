package main

import (
	"testing"
)

// generateRandomElements tests

func TestGenerateRandomElements_NormalSize(t *testing.T) {
	size := 100
	result := generateRandomElements(size)
	if len(result) != size {
		t.Errorf("expected length %d, got %d", size, len(result))
	}
}

func TestGenerateRandomElements_AllPositive(t *testing.T) {
	result := generateRandomElements(1000)
	for i, v := range result {
		if v <= 0 {
			t.Errorf("element at index %d is not positive: %d", i, v)
		}
	}
}

func TestGenerateRandomElements_ZeroSize(t *testing.T) {
	result := generateRandomElements(0)
	if result != nil {
		t.Errorf("expected nil for size 0, got %v", result)
	}
}

func TestGenerateRandomElements_NegativeSize(t *testing.T) {
	result := generateRandomElements(-5)
	if result != nil {
		t.Errorf("expected nil for negative size, got %v", result)
	}
}

func TestGenerateRandomElements_SizeOne(t *testing.T) {
	result := generateRandomElements(1)
	if len(result) != 1 {
		t.Errorf("expected length 1, got %d", len(result))
	}
}

// maximum tests

func TestMaximum_Normal(t *testing.T) {
	data := []int{3, 1, 4, 1, 5, 9, 2, 6}
	got, ok := maximum(data)
	if !ok {
		t.Fatal("expected ok=true, got false")
	}
	if got != 9 {
		t.Errorf("expected 9, got %d", got)
	}
}

func TestMaximum_SingleElement(t *testing.T) {
	data := []int{42}
	got, ok := maximum(data)
	if !ok {
		t.Fatal("expected ok=true, got false")
	}
	if got != 42 {
		t.Errorf("expected 42, got %d", got)
	}
}

func TestMaximum_EmptySlice(t *testing.T) {
	_, ok := maximum([]int{})
	if ok {
		t.Error("expected ok=false for empty slice")
	}
}

func TestMaximum_NilSlice(t *testing.T) {
	_, ok := maximum(nil)
	if ok {
		t.Error("expected ok=false for nil slice")
	}
}

func TestMaximum_AllSameValues(t *testing.T) {
	data := []int{7, 7, 7, 7}
	got, ok := maximum(data)
	if !ok {
		t.Fatal("expected ok=true, got false")
	}
	if got != 7 {
		t.Errorf("expected 7, got %d", got)
	}
}

func TestMaximum_MaxAtStart(t *testing.T) {
	data := []int{100, 1, 2, 3}
	got, ok := maximum(data)
	if !ok {
		t.Fatal("expected ok=true, got false")
	}
	if got != 100 {
		t.Errorf("expected 100, got %d", got)
	}
}

func TestMaximum_MaxAtEnd(t *testing.T) {
	data := []int{1, 2, 3, 100}
	got, ok := maximum(data)
	if !ok {
		t.Fatal("expected ok=true, got false")
	}
	if got != 100 {
		t.Errorf("expected 100, got %d", got)
	}
}

// maxChunks tests

func TestMaxChunks_MatchesSingleThread(t *testing.T) {
	data := generateRandomElements(10_000)
	want, _ := maximum(data)
	got, ok := maxChunks(data)
	if !ok {
		t.Fatal("expected ok=true, got false")
	}
	if got != want {
		t.Errorf("maxChunks=%d, maximum=%d: results differ", got, want)
	}
}

func TestMaxChunks_EmptySlice(t *testing.T) {
	_, ok := maxChunks([]int{})
	if ok {
		t.Error("expected ok=false for empty slice")
	}
}

func TestMaxChunks_NilSlice(t *testing.T) {
	_, ok := maxChunks(nil)
	if ok {
		t.Error("expected ok=false for nil slice")
	}
}

func TestMaxChunks_SmallSlice(t *testing.T) {
	data := []int{5, 3, 8, 1, 9, 2, 7, 4}
	got, ok := maxChunks(data)
	if !ok {
		t.Fatal("expected ok=true, got false")
	}
	if got != 9 {
		t.Errorf("expected 9, got %d", got)
	}
}
