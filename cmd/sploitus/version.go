package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version information
var (
	Version   = "0.2.0"
	BuildDate = "unknown"
	GitHash   = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Long:  `Show the Sploitus Crawler version, build date and Git hash`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Sploitus Crawler")
		fmt.Printf("Version: %s\n", Version)
		fmt.Printf("Build date: %s\n", BuildDate)
		fmt.Printf("Git Hash: %s\n", GitHash)
		fmt.Println("\nProject: https://github.com/scagogogo/sploitus-skills")
	},
}
