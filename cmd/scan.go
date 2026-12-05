package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/shivamx64/kubelintor/internal/scanner"
)

var (
	recursive bool
	format    string
)

var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Scan Kubernetes manifests",
	Long:  "Discover and analyze Kubernetes YAML and JSON manifests.",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]

		if format != "terminal" && format != "json" && format != "sarif" {
			return fmt.Errorf("unsupported output format: %s", format)
		}

		files, err := scanner.Discover(
			path,
			scanner.DiscoveryOptions{
				Recursive: recursive,
			},
		)

		if err != nil {
			return err
		}

		fmt.Println("KubeLintor")
		fmt.Println("----------")

		fmt.Printf("Input: %s\n", path)
		fmt.Printf("Files discovered: %d\n\n", len(files))

		for _, file := range files {
			fmt.Printf("  %s\n", file)
		}

		fmt.Println("\nDiscovery completed.")
		fmt.Println("Security analysis is not implemented yet.")

		return nil
	},
}

func init() {
	scanCmd.Flags().BoolVarP(
		&recursive,
		"recursive",
		"r",
		true,
		"Recursively discover manifest files",
	)

	scanCmd.Flags().StringVar(
		&format,
		"format",
		"terminal",
		"Output format: terminal, json, sarif",
	)
}
