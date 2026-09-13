package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"pi-zero-cec/cec"
)

var testCmdStr string

// testCmd represents the test command
var testCmd = &cobra.Command{
	Use:   "command",
	Short: "Send test command",
	Long: `
Send a test command to a local display without
deploying the UDP listener.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		commandName := args[0]

		fmt.Printf("[test] sending %s\n", commandName)

		result := cec.Send(commandName, config)

		if !result.Ok {
			return fmt.Errorf("%s: %s\n", commandName, result.Stderr)
		}
		fmt.Printf("OK %s\n", commandName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(testCmd)
}
