package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "file-organizer",
	Short: "A CLI tool to organize files in a directory",
	Long:  `File Organizer is a command-line application that helps you organize files in a specified directory based on their types.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("📦 File Organizer CLI")
		fmt.Println("Use 'file-organizer organizer --dir <path>' to organize your files.")
		fmt.Println("Example:")
		fmt.Println("  file-organizer organizer --dir ./Downloads")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Oops. An error while executing File Organizer: %s\n", err)
		os.Exit(1)
	}
}
