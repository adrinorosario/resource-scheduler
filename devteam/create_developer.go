package devteam

import (
	"bufio"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

// list of approved domains of expertise for a developer
var ExpertiseDomains = []string{
	"Backend",
	"Frontend",
	"Mobile",
	"Infrastructure",
	"AI/ML",
}

// a typical developer profile needed for projects
type Developer struct {
	ID              int
	Name            string
	Level           int
	DomainExpertise string
	Interests       []string
	SkillSet        []string
}

func createDeveloper() Developer {
	// initialise scanner object
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Create a new developer profile")

	var id, level int
	var name, domainExpertise string

	id = rand.IntN(100000000)

	fmt.Printf("Enter developer name: ")
	scanner.Scan()
	name = scanner.Text()

	fmt.Println("Enter engineering level (integer): ")
	scanner.Scan()
	level, err := strconv.Atoi(scanner.Text())
	if err != nil {
		log.Fatalf("Wrong input for engineering level: %v", err)
	}

	for idx, val := range ExpertiseDomains {
		fmt.Printf("%d:\t%s", idx+1, val)
	}

	var domainChoice int
	for {
		fmt.Printf("Enter the correct number: ")
		scanner.Scan()
		domainChoice, err = strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatalf("Wrong input for domain choice. Try again")
			continue
		}

		if domainChoice < 1 || domainChoice > len(ExpertiseDomains) {
			fmt.Println("Wrong choice. Try again...")
			continue
		}
		break
	}

	domainExpertise = ExpertiseDomains[domainChoice-1]

	fmt.Println("Enter the skillset (languages, frameworks, tools) separated by space: ")
	scanner.Scan()
	skillset := strings.Fields(scanner.Text())

	fmt.Println("What are your other interests (can be technical and non-technical): ")
	scanner.Scan()
	interests := strings.Fields(scanner.Text())

	var developer Developer = Developer{id, name, level, domainExpertise, interests, skillset}

	// append to global list of org's developers
	OrgDevelopers = append(OrgDevelopers, developer)

	return developer
}

// init function for testing
func Init() {

}
