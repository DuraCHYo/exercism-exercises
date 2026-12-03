package techpalace
import (
	"fmt"
	"strings"
)
// WelcomeMessage returns a welcome message for the customer.
func WelcomeMessage(customer string) string {
	res := fmt.Sprintf("Welcome to the Tech Palace, %s", strings.ToUpper(customer))
	return res
}

// AddBorder adds a border to a welcome message.
func AddBorder(welcomeMsg string, numStarsPerLine int) string {
	res := fmt.Sprintf("%s", strings.Repeat("*", numStarsPerLine)) + "\n" + welcomeMsg + "\n" + fmt.Sprintf("%s", strings.Repeat("*", numStarsPerLine))
	return res
}

// CleanupMessage cleans up an old marketing message.
func CleanupMessage(oldMsg string) string {
	res := strings.TrimSpace(strings.ReplaceAll(oldMsg,"*", ""))
	return res
}
