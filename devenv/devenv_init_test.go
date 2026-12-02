package devenv

import (
	"flag"
	"testing"
)

func DevenvInitTest(t *testing.T) {
	// command line flags
	var (
		projectName      = flag.String("name", "defaultProject", "Name of the project")
		projectDirectory = flag.String("dir", ".", "Project directory")
	)

	t.Logf("Testing project %v with directory %v", *projectName, *projectDirectory)

	Init()
}
