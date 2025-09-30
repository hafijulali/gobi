package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	uploadLocalPath  string
	uploadRemotePath string
	uploadOverride   bool
	uploadConcurrent int
)

// uploadCmd represents the upload command
var uploadCmd = &cobra.Command{
	Use:     "upload [local-path] [remote-path]",
	Aliases: []string{"up"},
	Short:   "Upload a local file or directory to Filebrowser",
	Long: `Uploads a specified local file or an entire directory to a remote path
on the Filebrowser server. If a directory is specified, its contents will be
recursively uploaded.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		uploadLocalPath = args[0]
		uploadRemotePath = args[1]

		fmt.Printf("Uploading %s to %s...\n", uploadLocalPath, uploadRemotePath)

		res, err := client.Upload(uploadLocalPath, uploadRemotePath, uploadOverride, uploadConcurrent)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error uploading: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Upload successful. Resources created/updated:")
		for _, r := range res {
			fmt.Println("- ", r)
		}
	},
}

func init() {
	rootCmd.AddCommand(uploadCmd)

	uploadCmd.Flags().BoolVarP(&uploadOverride, "override", "o", false, "Override existing files on the remote server")
	uploadCmd.Flags().IntVarP(&uploadConcurrent, "concurrent", "c", 10, "Number of concurrent uploads for directories")
}
