package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"hafijul.dev/gobi/app/filebrowser"
)

var (
	listRemotePath string
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:     "list [remote-path]",
	Aliases: []string{"ls"},
	Short:   "List contents of a remote directory on Filebrowser",
	Long: `Lists the files and directories present in a specified remote path
on the Filebrowser server.`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		listRemotePath = args[0]

		res, err := client.List(listRemotePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error listing: %v\n", err)
			os.Exit(1)
		}

		if jsonOutput {
			jsonBytes, err := json.MarshalIndent(res, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error marshalling to json: %v\n", err)
				os.Exit(1)
			}
			fmt.Println(string(jsonBytes))
			return
		}

		w := new(tabwriter.Writer)
		w.Init(os.Stdout, 0, 8, 2, ' ', 0)
		fmt.Fprintln(w, "Name\tSize\tDirectory")
		fmt.Fprintln(w, "----\t----\t---------")

		for _, item := range res {
			fileItem, ok := item.(filebrowser.FileItem)
			if !ok {
				fmt.Fprintf(os.Stderr, "Error: could not cast to filebrowser.FileItem\n")
				continue
			}
			fmt.Fprintf(w, "%s\t%s\t%t\n", fileItem.Name, humanizeSize(fileItem.Size), fileItem.IsDir)
		}
		w.Flush()
	},
}

func humanizeSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func init() {
	rootCmd.AddCommand(listCmd)
}
