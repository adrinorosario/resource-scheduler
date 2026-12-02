package project

import (
	"bufio"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"resource_scheduling/devteam"
	"strconv"
	"strings"
)

func createProject() ProjectSettings {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println(strings.Repeat("=", 40))
	fmt.Println("Initialise new project")
	fmt.Println(strings.Repeat("=", 40))

	// record project init inputs
	var projectName, projectType, status string
	var teamSize, projectId int
	var devTeam []devteam.Developer

	projectId = rand.IntN(100000000)

	fmt.Printf("Enter project name: ")
	scanner.Scan()
	projectName = scanner.Text()

	projectType = recordProjectType(scanner)
	teamSize = devTeamSize(scanner)
	status = "Initiating"

	// choose dev team for the project
	// devTeam = composeDevTeam(teamSize) // pass max size for the team

	var project = ProjectSettings{
		ProjectID:      projectId,
		ProjectName:    projectName,
		ProjectType:    ProjectType(projectType),
		ProgressStatus: ProjectStatus(status),
		TeamSize:       teamSize,
		DeveloperTeam:  devTeam,
	}

	Projects = append(Projects, project)

	return project
}

func recordProjectType(scanner *bufio.Scanner) string {

	for {
		fmt.Println("Choose the project type from the following (input the correct number):")

		for idx, projType := range ProjectTypes {
			fmt.Printf("%d:\t%v", idx+1, projType)
		}

		var projTypeOption int
		fmt.Printf("Enter project type: ")
		scanner.Scan()
		projTypeOption, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatalf("Invalid input type. Try again")
			continue
		}

		if projTypeOption <= 0 || projTypeOption > len(ProjectTypes) {
			fmt.Print("Invalid choice. Select the correct option...")
			continue
		}

		var selectedProjectType string = ProjectTypes[projTypeOption-1]

		return selectedProjectType
	}

}

func devTeamSize(scanner *bufio.Scanner) int {

	for {
		fmt.Println("Enter required team size: ")
		var teamSize int
		scanner.Scan()
		teamSize, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal("Wrong input type. Try again")
			continue
		}

		if teamSize <= 2 {
			fmt.Println("You need at least 2 people in a team...")
			continue
		}
		return teamSize
	}
}
