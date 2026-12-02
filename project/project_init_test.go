package project

import (
	"os"
	"testing"
)

func TestProjectInit(t *testing.T) {
	// reset global state before tests
	Projects = []ProjectSettings{}

	// simulated inputs with wrong choices
	simulatedInputs := "Helix\n" +
		"10\n" + // invalid project type
		"3\n" + // valid project type
		"1\n" + // invalid dev team size
		"3\n" // valid dev team size

	// replace stdin temporarily
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create pipe: %v", err)
	}

	origStdIn := os.Stdin
	os.Stdin = reader
	defer func() {
		os.Stdin = origStdIn // restore originial stdin after tests complete
	}()

	// write the fake input and close the writer
	if _, err := writer.Write([]byte(simulatedInputs)); err != nil {
		t.Fatalf("Failed to write the simulated input: %v", err)
	}
	writer.Close()

	// run the function
	got := createProject()

	// verify the returned struct
	if got.ProjectName != "Helix" {
		t.Errorf("Project Name = %q; want %q", got.ProjectName, "Helix")
	}
	if got.ProjectType != "Infrastructure" {
		t.Errorf("Project type = %v; want Infrastructure", got.ProjectType)
	}
	if got.TeamSize != 3 {
		t.Errorf("Team size = %d; want %d", got.TeamSize, 3)
	}

	// check if project was added to global project slice
	if len(Projects) != 1 {
		t.Fatalf("len(Projects) = %d; want 1", len(Projects))
	}
}
