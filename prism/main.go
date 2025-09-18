package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "prism",
	Short: "PRISM Inspector - Universal inspection system",
}

var scanCmd = &cobra.Command{
	Use:   "scan [target]",
	Short: "Scan a target for SBOM, vulnerabilities, and policies",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		target := args[0]
		fmt.Printf("Scanning target: %s\n", target)
		// TODO: Implement scanning logic
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
