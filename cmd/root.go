package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cachesheet",
	Short: "Convert Google Sheets or Airtable into a fast REST API with caching",
	Long: `CacheSheet is a CLI tool that converts Google Sheets or Airtable 
into a fast REST API with caching capabilities. 

It provides a simple way to expose your spreadsheet data as a REST API 
without the need for complex backend infrastructure.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.
}
