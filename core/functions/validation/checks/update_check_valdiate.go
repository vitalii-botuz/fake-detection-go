package checks

import "fmt"

func ValidateUpdateCheck(
	userInput *string,
	checkResult *string,
) error {
	if userInput != nil && *userInput == "" {
		return fmt.Errorf("invalid user input")
	}

	if checkResult != nil && *checkResult == "" {
		return fmt.Errorf("invalid check result")
	}

	return nil
}
