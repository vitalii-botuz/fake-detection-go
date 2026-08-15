package checks

import "fmt"

func ValidateAddCheck(
	userID int,
	userInput string,
	checkResult string,
) error {
	if userID <= 0 {
		return fmt.Errorf("invalid user ID")
	}

	if userInput == "" {
		return fmt.Errorf("invalid user input")
	}

	if checkResult == "" {
		return fmt.Errorf("invalid check result")
	}

	return nil
}
