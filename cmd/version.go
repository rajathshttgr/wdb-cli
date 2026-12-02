package cmd

import (
    "fmt"
    "github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
    Use:   "version",
    Short: "Print CLI version",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Println("wdb version 0.0.0")
    },
}

func init() {
    rootCmd.AddCommand(versionCmd)
}
