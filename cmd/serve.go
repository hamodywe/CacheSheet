package cmd

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hamodywe/CacheSheet/internal/providers"
	"github.com/hamodywe/CacheSheet/internal/server"
	"github.com/hamodywe/CacheSheet/internal/types"
	"github.com/spf13/cobra"
)

var (
	provider        string
	sheetID         string
	apiKey          string
	port            int
	refreshInterval int
	tableName       string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the CacheSheet API server",
	Long: `Start the CacheSheet API server that converts your Google Sheets 
or Airtable data into a REST API with caching.

Examples:
  # Serve Google Sheets data
  cachesheet serve --provider google-sheets --sheet-id 1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms --api-key your-api-key

  # Serve Airtable data with custom port and refresh interval
  cachesheet serve --provider airtable --sheet-id appXXXXXXXXXXXXXX --api-key your-api-key --port 3000 --refresh-interval 10 --table-name "My Table"

  # You can also set API keys via environment variables:
  export GOOGLE_SHEETS_API_KEY=your-google-api-key
  export AIRTABLE_API_KEY=your-airtable-api-key
  cachesheet serve --provider google-sheets --sheet-id your-sheet-id`,
	Run: runServe,
}

func runServe(cmd *cobra.Command, args []string) {
	// Validate required flags
	if provider == "" {
		fmt.Fprintln(os.Stderr, "Error: --provider flag is required")
		os.Exit(1)
	}

	if provider != "google-sheets" && provider != "airtable" {
		fmt.Fprintln(os.Stderr, "Error: --provider must be either 'google-sheets' or 'airtable'")
		os.Exit(1)
	}

	if sheetID == "" {
		fmt.Fprintln(os.Stderr, "Error: --sheet-id flag is required")
		os.Exit(1)
	}

	// Check for API key in flag or environment variable
	if apiKey == "" {
		if provider == "google-sheets" {
			apiKey = os.Getenv("GOOGLE_SHEETS_API_KEY")
		} else if provider == "airtable" {
			apiKey = os.Getenv("AIRTABLE_API_KEY")
		}
	}

	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Error: --api-key flag is required or set the appropriate environment variable")
		fmt.Fprintln(os.Stderr, "  Google Sheets: GOOGLE_SHEETS_API_KEY")
		fmt.Fprintln(os.Stderr, "  Airtable: AIRTABLE_API_KEY")
		os.Exit(1)
	}

	// Create the appropriate provider
	var dataProvider types.Provider
	var err error

	switch provider {
	case "google-sheets":
		dataProvider, err = providers.NewGoogleSheetsProvider(sheetID, apiKey)
		if err != nil {
			log.Fatalf("Failed to create Google Sheets provider: %v", err)
		}
	case "airtable":
		dataProvider, err = providers.NewAirtableProvider(sheetID, apiKey, tableName)
		if err != nil {
			log.Fatalf("Failed to create Airtable provider: %v", err)
		}
	}

	// Create server
	refreshDuration := time.Duration(refreshInterval) * time.Minute
	srv := server.NewServer(dataProvider, refreshDuration)

	// Load initial data
	if err := srv.LoadInitialData(); err != nil {
		log.Fatalf("Failed to load initial data: %v", err)
	}

	// Start background refresh
	srv.StartBackgroundRefresh()

	// Setup graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Shutting down server...")
		srv.Stop()
		os.Exit(0)
	}()

	// Start server
	log.Printf("CacheSheet Server Configuration:")
	log.Printf("Provider: %s", provider)
	log.Printf("Sheet/Base ID: %s", sheetID)
	if provider == "airtable" && tableName != "" {
		log.Printf("Table Name: %s", tableName)
	}
	log.Printf("Port: %d", port)
	log.Printf("Refresh Interval: %d minutes", refreshInterval)
	log.Println()

	if err := srv.Start(port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func init() {
	rootCmd.AddCommand(serveCmd)

	// Define flags for the serve command
	serveCmd.Flags().StringVarP(&provider, "provider", "p", "", "Data provider (required: google-sheets or airtable)")
	serveCmd.Flags().StringVarP(&sheetID, "sheet-id", "s", "", "Sheet or table ID (required)")
	serveCmd.Flags().StringVarP(&apiKey, "api-key", "k", "", "API key for the provider (can also use environment variables)")
	serveCmd.Flags().IntVar(&port, "port", 8080, "Port to run the server on (default: 8080)")
	serveCmd.Flags().IntVar(&refreshInterval, "refresh-interval", 5, "Data refresh interval in minutes (default: 5)")
	serveCmd.Flags().StringVar(&tableName, "table-name", "", "Table name for Airtable (default: 'Table 1')")

	// Mark required flags
	serveCmd.MarkFlagRequired("provider")
	serveCmd.MarkFlagRequired("sheet-id")
}
