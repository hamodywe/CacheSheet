package types

// Row represents a single row of data as key-value pairs
type Row map[string]string

// Provider defines the interface for data providers
type Provider interface {
	// FetchData retrieves all data from the provider
	FetchData() ([]Row, error)

	// AddRow adds a new row to the provider
	AddRow(row Row) error

	// UpdateRow updates an existing row in the provider
	UpdateRow(index int, row Row) error

	// GetProviderName returns the name of the provider
	GetProviderName() string
}

// Config holds the configuration for providers
type Config struct {
	Provider  string
	SheetID   string
	APIKey    string
	TableName string // Used for Airtable
}
