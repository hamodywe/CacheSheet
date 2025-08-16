package providers

import (
	"fmt"

	"github.com/hamodywe/CacheSheet/internal/types"
	"github.com/mehanizm/airtable"
)

// AirtableProvider implements the Provider interface for Airtable
type AirtableProvider struct {
	client    *airtable.Client
	baseID    string
	tableName string
	apiKey    string
}

// NewAirtableProvider creates a new Airtable provider
func NewAirtableProvider(baseID, apiKey, tableName string) (*AirtableProvider, error) {
	client := airtable.NewClient(apiKey)

	// Default table name if not provided
	if tableName == "" {
		tableName = "Table 1"
	}

	return &AirtableProvider{
		client:    client,
		baseID:    baseID,
		tableName: tableName,
		apiKey:    apiKey,
	}, nil
}

// FetchData retrieves all data from the Airtable base
func (a *AirtableProvider) FetchData() ([]types.Row, error) {
	table := a.client.GetTable(a.baseID, a.tableName)

	// Fetch all records
	records, err := table.GetRecords().ReturnFields().Do()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch data from Airtable: %w", err)
	}

	var rows []types.Row
	for _, record := range records.Records {
		row := make(types.Row)
		for fieldName, fieldValue := range record.Fields {
			// Convert field value to string
			row[fieldName] = fmt.Sprintf("%v", fieldValue)
		}
		rows = append(rows, row)
	}

	return rows, nil
}

// AddRow adds a new row to the Airtable base
func (a *AirtableProvider) AddRow(row types.Row) error {
	table := a.client.GetTable(a.baseID, a.tableName)

	// Convert types.Row to map[string]any for airtable.Record.Fields
	fields := make(map[string]any)
	for key, value := range row {
		fields[key] = value
	}

	// Create the record
	record := &airtable.Record{
		Fields: fields,
	}

	// Create records wrapper
	records := &airtable.Records{
		Records: []*airtable.Record{record},
	}

	_, err := table.AddRecords(records)
	if err != nil {
		return fmt.Errorf("failed to add row to Airtable: %w", err)
	}

	return nil
}

// UpdateRow updates an existing row in the Airtable base
func (a *AirtableProvider) UpdateRow(index int, row types.Row) error {
	table := a.client.GetTable(a.baseID, a.tableName)

	// First, get all records to find the record at the given index
	records, err := table.GetRecords().ReturnFields().Do()
	if err != nil {
		return fmt.Errorf("failed to fetch records: %w", err)
	}

	if index < 0 || index >= len(records.Records) {
		return fmt.Errorf("row index %d out of range", index)
	}

	// Get the record ID at the specified index
	recordID := records.Records[index].ID

	// Convert types.Row to map[string]any for airtable.Record.Fields
	fields := make(map[string]any)
	for key, value := range row {
		fields[key] = value
	}

	// Update the record
	record := &airtable.Record{
		ID:     recordID,
		Fields: fields,
	}

	// Create records wrapper
	updateRecords := &airtable.Records{
		Records: []*airtable.Record{record},
	}

	_, err = table.UpdateRecords(updateRecords)
	if err != nil {
		return fmt.Errorf("failed to update row in Airtable: %w", err)
	}

	return nil
}

// GetProviderName returns the name of the provider
func (a *AirtableProvider) GetProviderName() string {
	return "Airtable"
}
