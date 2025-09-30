package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	downloadLocalPath  string
	downloadRemotePath string
)

// downloadCmd represents the download command
var downloadCmd = &cobra.Command{
	Use:     "download [remote-path] [local-path]",
	Aliases: []string{"dn", "down"},
	Short:   "Download a remote file or directory from Filebrowser",
	Long: `Downloads a specified remote file or an entire directory from the Filebrowser
	server to a local path.
	If the remote path is a file, the local path can be a file path or a directory.
	If the remote path is a directory, the local path must be a directory.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		downloadRemotePath = args[0]
		downloadLocalPath = args[1]

		fmt.Printf("Downloading %s to %s ...\n", downloadRemotePath, downloadLocalPath)
		res, err := client.Download(downloadLocalPath, downloadRemotePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error downloading: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Download successful. Files downloaded:")
		for _, r := range res {
			fmt.Println("- ", r)
		}
	},
}

func init() {
	rootCmd.AddCommand(downloadCmd)
}
