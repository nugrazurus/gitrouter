package output

import (
	"fmt"
	"os"

	"github.com/fatih/color"
)

var (
	// Color functions
	bold      = color.New(color.Bold).SprintFunc()
	green     = color.New(color.FgGreen).SprintFunc()
	red       = color.New(color.FgRed).SprintFunc()
	yellow    = color.New(color.FgYellow).SprintFunc()
	cyan      = color.New(color.FgCyan).SprintFunc()
	boldGreen = color.New(color.Bold, color.FgGreen).SprintFunc()
	boldRed   = color.New(color.Bold, color.FgRed).SprintFunc()
)

// Success prints a success message.
func Success(msg string) {
	fmt.Printf("%s %s\n", green("✓"), msg)
}

// SuccessBold prints a bold success message.
func SuccessBold(msg string) {
	fmt.Printf("%s %s\n", boldGreen("✓"), bold(msg))
}

// Error prints an error message.
func Error(msg string) {
	fmt.Fprintf(os.Stderr, "%s %s\n", red("✗"), msg)
}

// ErrorBold prints a bold error message.
func ErrorBold(msg string) {
	fmt.Fprintf(os.Stderr, "%s %s\n", boldRed("✗"), bold(msg))
}

// Warning prints a warning message.
func Warning(msg string) {
	fmt.Printf("%s %s\n", yellow("!"), msg)
}

// Info prints an info message.
func Info(msg string) {
	fmt.Printf("%s %s\n", cyan("→"), msg)
}

// Header prints a header/title.
func Header(msg string) {
	fmt.Printf("\n%s\n", bold(cyan(msg)))
}

// Print prints a normal message.
func Print(msg string) {
	fmt.Println(msg)
}

// Printf prints a formatted message.
func Printf(format string, args ...interface{}) {
	fmt.Printf(format, args...)
}

// TableHeader prints a table header.
func TableHeader(columns ...string) {
	for i, col := range columns {
		fmt.Printf("%s", bold(col))
		if i < len(columns)-1 {
			fmt.Print("  ")
		}
	}
	fmt.Println()
}

// TableRow prints a table row.
func TableRow(columns ...string) {
	for i, col := range columns {
		fmt.Printf("%s", col)
		if i < len(columns)-1 {
			fmt.Print("  ")
		}
	}
	fmt.Println()
}

// Separator prints a separator line.
func Separator(length int) {
	for i := 0; i < length; i++ {
		fmt.Print("-")
	}
	fmt.Println()
}

// Prompt asks for user input and returns the response.
func Prompt(label string, defaultValue string) string {
	if defaultValue != "" {
		fmt.Printf("%s [%s]: ", cyan(label), defaultValue)
	} else {
		fmt.Printf("%s: ", cyan(label))
	}

	var response string
	fmt.Scanln(&response)

	if response == "" && defaultValue != "" {
		return defaultValue
	}
	return response
}

// PromptRequired asks for user input, requiring a response.
func PromptRequired(label string) string {
	for {
		fmt.Printf("%s: ", cyan(label))
		var response string
		fmt.Scanln(&response)

		if response != "" {
			return response
		}
		Warning("This field is required")
	}
}

// Confirm asks for confirmation and returns true if yes.
func Confirm(label string) bool {
	fmt.Printf("%s [y/N]: ", cyan(label))
	var response string
	fmt.Scanln(&response)
	return response == "y" || response == "Y"
}

// Dim prints dimmed text (less prominent).
func Dim(msg string) {
	color.New(color.FgHiBlack).Println(msg)
}

// Bold returns a bold formatted string.
func Bold(msg string) string {
	return bold(msg)
}

// Green returns a green formatted string.
func Green(msg string) string {
	return green(msg)
}

// Cyan returns a cyan formatted string.
func Cyan(msg string) string {
	return cyan(msg)
}