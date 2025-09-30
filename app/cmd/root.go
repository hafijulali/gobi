package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"hafijul.dev/gobi/app/filebrowser"
	"hafijul.dev/gopack/app/core/config"
	"hafijul.dev/gopack/app/pkg/logger"
)

var (
	client     *filebrowser.Client
	jsonOutput bool
	logLevel   string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gobi",
	Short: "A CLI client for Filebrowser.org",
	Long: `A command-line interface (CLI) client for interacting with a Filebrowser.org instance.

This tool allows you to upload, download, delete, and list files and directories
on your self-hosted Filebrowser server.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Initialize the client before any command runs
		host := viper.GetString("GOBI_HOST")
		username := viper.GetString("GOBI_USERNAME")
		password := viper.GetString("GOBI_PASSWORD")
		recaptcha := viper.GetString("recaptcha")
		insecure := viper.GetBool("insecure")

		if host == "" {
			return fmt.Errorf("host is required. Please set it using --host or GOBI_HOST environment variable")
		}
		if username == "" {
			return fmt.Errorf("username is required. Please set it using --username or GOBI_USERNAME environment variable")
		}
		if password == "" {
			return fmt.Errorf("password is required. Please set it using --password or GOBI_PASSWORD environment variable")
		}

		client = filebrowser.NewClient(host, username, password, recaptcha, insecure)
		_, err := client.Connect()
		if err != nil {
			return fmt.Errorf("failed to connect to Filebrowser: %w", err)
		}
		return nil
	},
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here, will be global to your application.
	rootCmd.PersistentFlags().StringP("host", "H", "", "Filebrowser host URL (e.g., http://localhost:8080)")
	rootCmd.PersistentFlags().StringP("username", "u", "", "Filebrowser username")
	rootCmd.PersistentFlags().StringP("password", "p", "", "Filebrowser password")
	rootCmd.PersistentFlags().String("recaptcha", "", "Recaptcha token (if required by Filebrowser)")
	rootCmd.PersistentFlags().BoolP("insecure", "k", false, "Allow insecure server connections when using SSL")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output in json format")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "Log level (debug, info, warn, error, fatal)")

	viper.BindPFlag("host", rootCmd.PersistentFlags().Lookup("host"))
	viper.BindPFlag("username", rootCmd.PersistentFlags().Lookup("username"))
	viper.BindPFlag("password", rootCmd.PersistentFlags().Lookup("password"))
	viper.BindPFlag("recaptcha", rootCmd.PersistentFlags().Lookup("recaptcha"))
	viper.BindPFlag("insecure", rootCmd.PersistentFlags().Lookup("insecure"))
}

func initConfig() {
	// Set log level
	if logLevel == "debug" {
		logger.NewConsoleLogger()
	} else {
		logger.NewFileLogger()
	}

	if err := logger.SetLogLevel(logLevel); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	viper.SetEnvPrefix("GOBI")
	viper.AutomaticEnv()
	config.Load(".")
}
