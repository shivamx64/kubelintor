package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	version = "dev"
	commit  = "unknown"
)

var rootCmd = &cobra.Command{
	Use:   "kubelintor",
	Short: "A Kubernetes configuration security scanner",
	Long: `KubeLintor is a static analysis tool that identifies
security misconfigurations and questionable configurations
in Kubernetes manifests.

It works offline and does not require a Kubernetes cluster.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(scanCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(rulesCmd)
}

func printVersion() {
	fmt.Printf("KubeLintor %s\n", version)
	fmt.Printf("Commit: %s\n", commit)
}
