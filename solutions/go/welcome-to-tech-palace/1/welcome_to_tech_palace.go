package techpalace
import "strings"

func WelcomeMessage(customer string) string {
	return "Welcome to the Tech Palace, " + strings.ToUpper(customer)
}

func AddBorder(welcomeMsg string, numStarsPerLine int) string {
	return (strings.Repeat("*", numStarsPerLine) + "\n" + welcomeMsg + "\n" + strings.Repeat("*", numStarsPerLine))
}

// CleanupMessage cleans up an old marketing message.
func CleanupMessage(oldMsg string) string {
    withoutLines  := strings.Split(oldMsg, "\n")[1]
    withoutStars  := strings.Trim(withoutLines,"*")
    withoutSpaces := strings.Trim(withoutStars, " ")
    return withoutSpaces
}
