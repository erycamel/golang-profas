package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// Upper-case flag state variable
var caps bool

var greetCmd = &cobra.Command{
	Use:   "greet [name]",
	Short: "Greets the user by name",
	Args:  cobra.ExactArgs(1), // Requires exactly 1 argument (the name)
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		greeting := fmt.Sprintf("Hello, %s!", name)

		if caps {
			greeting = strings.ToUpper(greeting)
		}

		fmt.Println(greeting)
	},
}

func init() {
	// Register the greet subcommand to the main application
	rootCmd.AddCommand(greetCmd)

	// Bind the "--caps" / "-c" flag to the caps variable locally
	greetCmd.Flags().BoolVarP(&caps, "caps", "c", false, "Print the greeting in ALL CAPS")
}

// go run main.go greet Alice
// # Output: Hello, Alice!