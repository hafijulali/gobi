package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	deleteRemotePath string
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete [remote-path]",
	Short: "Delete a remote file or directory from Filebrowser",
	Long:  `Deletes a specified remote file or an entire directory from the Filebrowser server.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		deleteRemotePath = args[0]

		fmt.Printf("Deleting %s...\n", deleteRemotePath)

		res, err := client.Delete(deleteRemotePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error deleting: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Deletion successful. Resources deleted:")
		for _, r := range res {
			fmt.Println("- ", r)
		}
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
