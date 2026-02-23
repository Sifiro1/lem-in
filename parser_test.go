package main

import (
	"strings"
	"testing"
)

func TestParseInput_Valid(t *testing.T) {
	input := `4
##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1
`
	farm, err := ParseInput(input)
	if err != nil {
		t.Fatalf("ParseInput: %v", err)
	}
	if farm.Ants != 4 {
		t.Errorf("Ants = %d, want 4", farm.Ants)
	}
	if farm.Start != "0" {
		t.Errorf("Start = %q, want 0", farm.Start)
	}
	if farm.End != "1" {
		t.Errorf("End = %q, want 1", farm.End)
	}
	if len(farm.Rooms) != 4 {
		t.Errorf("len(Rooms) = %d, want 4", len(farm.Rooms))
	}
	if len(farm.Links) != 3 {
		t.Errorf("len(Links) = %d, want 3", len(farm.Links))
	}
}

func TestParseInput_InvalidAnts(t *testing.T) {
	tests := []string{
		"0\n##start\na 0 0\n##end\nb 1 1\na-b",
		"-1\n##start\na 0 0\n##end\nb 1 1\na-b",
		"abc\n##start\na 0 0\n##end\nb 1 1\na-b",
		"",
		"# only comment",
	}
	for _, input := range tests {
		_, err := ParseInput(input)
		if err == nil {
			t.Errorf("ParseInput(%q) expected error", input)
		}
		if err != nil && !strings.HasPrefix(err.Error(), "ERROR:") {
			t.Errorf("ParseInput error should start with ERROR: %v", err)
		}
	}
}

func TestParseInput_NoStart(t *testing.T) {
	input := `1
##end
b 1 1
a 0 0
a-b
b-a
`
	_, err := ParseInput(input)
	if err == nil {
		t.Fatal("expected error when no ##start")
	}
}

func TestParseInput_NoPath(t *testing.T) {
	input := `2
##start
a 0 0
##end
b 1 1
c 2 2
a-c
`
	_, err := ParseInput(input)
	if err == nil {
		t.Fatal("expected error when no path start to end")
	}
}

func TestParseInput_DuplicateRoom(t *testing.T) {
	input := `1
##start
a 0 0
##end
a 1 1
a-a
`
	_, err := ParseInput(input)
	if err == nil {
		t.Fatal("expected error for duplicate room")
	}
}

func TestParseInput_LinkToUnknownRoom(t *testing.T) {
	input := `1
##start
a 0 0
##end
b 1 1
a-b
b-c
`
	_, err := ParseInput(input)
	if err == nil {
		t.Fatal("expected error for link to unknown room")
	}
}
