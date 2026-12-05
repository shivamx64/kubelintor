package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "List available security rules",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("KubeLintor security rules")
		fmt.Println("-------------------------")
		fmt.Println("No security rules implemented yet.")
	},
}
