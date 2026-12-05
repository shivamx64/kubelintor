package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Display KubeLintor version",
	Run: func(cmd *cobra.Command, args []string) {
		printVersion()
		fmt.Println("Kubernetes static configuration analyzer")
	},
}
