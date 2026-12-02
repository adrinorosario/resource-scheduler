package devteam

import (
	"os"
	"reflect"
	"testing"
)

func TestCreateDeveloper(t *testing.T) {
	// reset global state before test
	OrgDevelopers = []Developer{}

	// simulated input with wrong choices
	simulatedInputs := "Adrino\n" +
		"9\n" +
		"20\n" + // invalid expertise domain
		"2\n" +
		"Go python java\n" +
		"Chess Hiking\n"

	// create os pipe and replace stdin temporarily
	read, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("Error: Failed to create pipe %v", err)
	}

	origStdIn := os.Stdin
	os.Stdin = read
	defer func() {
		os.Stdin = origStdIn //restore the original stdIn after test finishes
	}()

	// write fake input and close writer so scanner reaches EOF
	if _, err := writer.Write([]byte(simulatedInputs)); err != nil {
		t.Fatalf("Failed to write simulated input: %v", err)
	}
	writer.Close()

	// run the function
	got := createDeveloper()

	// verify the returned struct
	if got.Name != "Adrino" {
		t.Errorf("Name = %q; want %q", got.Name, "Adrino")
	}
	if got.Level != 9 {
		t.Errorf("Level = %d; want %d", got.Level, 9)
	}
	if got.DomainExpertise != "Frontend" {
		t.Errorf("Fronted = %q; want %q", got.DomainExpertise, "Frontend")
	}

	wantSkills := []string{"Go", "python", "java"}
	if !reflect.DeepEqual(got.SkillSet, wantSkills) {
		t.Errorf("Skillset = %v; want %v", got.SkillSet, wantSkills)
	}

	wantInterests := []string{"Chess", "Hiking"}
	if !reflect.DeepEqual(got.Interests, wantInterests) {
		t.Errorf("Interests: %v; want %v", got.Interests, wantInterests)
	}

	// check if it was added to the global developers slice
	if len(OrgDevelopers) != 1 {
		t.Fatalf("len(OrgDevelopers) = %d; want 1", len(OrgDevelopers))
	}
}
