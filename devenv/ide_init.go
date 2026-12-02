package devenv

import (
	"fmt"
)

func chooseStartingPoint() bool {
	fmt.Println("Choose the application being used (enter the correct number):")

	var IDE int
	var Task int

	for index, val := range ValidIdes {
		fmt.Printf("%v\t%v\n", index+1, val)
	}
	fmt.Println("Enter your choice: ")

	_, ideErr := fmt.Scan(&IDE)
	if ideErr != nil || IDE <= 0 || IDE > len(ValidIdes) {
		fmt.Println("Incorrect input choice. Enter the correct input number and try again...")
		return false
	}

	fmt.Printf("Chosen IDE: %v\n", ValidIdes[IDE-1])

	fmt.Println("Enter the task you are performing (enter the correct number):")
	for index, task := range validTasks {
		fmt.Printf("%v\t%v\n", index+1, task)
	}
	fmt.Println("Enter your choice: ")

	_, taskErr := fmt.Scan(&Task)
	if taskErr != nil || Task <= 0 || Task > len(validTasks) {
		fmt.Println("Incorrect input choice. Enter the correct input number and try again...")
		return false
	}

	fmt.Printf("Chosen task: %v\n", validTasks[Task-1])

	var validTaskName string = validTasks[Task-1]
	var validIdeName string = ValidIdes[IDE-1]

	return ValidateIDE(validTaskName, validIdeName)
}
