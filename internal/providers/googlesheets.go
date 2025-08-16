package providers

import (
	"context"
	"fmt"

	"github.com/hamodywe/CacheSheet/internal/types"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

// GoogleSheetsProvider implements the Provider interface for Google Sheets
type GoogleSheetsProvider struct {
	service *sheets.Service
	sheetID string
	apiKey  string
}

// NewGoogleSheetsProvider creates a new Google Sheets provider
func NewGoogleSheetsProvider(sheetID, apiKey string) (*GoogleSheetsProvider, error) {
	ctx := context.Background()
	service, err := sheets.NewService(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Google Sheets service: %w", err)
	}

	return &GoogleSheetsProvider{
		service: service,
		sheetID: sheetID,
		apiKey:  apiKey,
	}, nil
}

// FetchData retrieves all data from the Google Sheet
func (g *GoogleSheetsProvider) FetchData() ([]types.Row, error) {
	ctx := context.Background()

	// Get all data from the sheet
	resp, err := g.service.Spreadsheets.Values.Get(g.sheetID, "A:ZZ").Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch data from Google Sheets: %w", err)
	}

	if len(resp.Values) == 0 {
		return []types.Row{}, nil
	}

	// First row contains headers
	headers := make([]string, len(resp.Values[0]))
	for i, header := range resp.Values[0] {
		if str, ok := header.(string); ok {
			headers[i] = str
		} else {
			headers[i] = fmt.Sprintf("Column%d", i+1)
		}
	}

	// Convert remaining rows to map format
	var rows []types.Row
	for i := 1; i < len(resp.Values); i++ {
		row := make(types.Row)
		for j, cell := range resp.Values[i] {
			if j < len(headers) {
				if str, ok := cell.(string); ok {
					row[headers[j]] = str
				} else {
					row[headers[j]] = fmt.Sprintf("%v", cell)
				}
			}
		}
		// Fill missing columns with empty strings
		for j := len(resp.Values[i]); j < len(headers); j++ {
			row[headers[j]] = ""
		}
		rows = append(rows, row)
	}

	return rows, nil
}

// AddRow adds a new row to the Google Sheet
func (g *GoogleSheetsProvider) AddRow(row types.Row) error {
	ctx := context.Background()

	// First, get the current data to determine headers and find next empty row
	resp, err := g.service.Spreadsheets.Values.Get(g.sheetID, "A:ZZ").Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to get current data: %w", err)
	}

	var headers []string
	nextRow := 1 // Default to row 1 if sheet is empty

	if len(resp.Values) > 0 {
		// Extract headers from first row
		for _, header := range resp.Values[0] {
			if str, ok := header.(string); ok {
				headers = append(headers, str)
			}
		}
		nextRow = len(resp.Values) + 1
	} else {
		// If sheet is empty, create headers from the row keys
		for key := range row {
			headers = append(headers, key)
		}
		// Add headers first
		headerRange := "A1"
		headerValues := make([]interface{}, len(headers))
		for i, header := range headers {
			headerValues[i] = header
		}

		_, err = g.service.Spreadsheets.Values.Update(g.sheetID, headerRange, &sheets.ValueRange{
			Values: [][]interface{}{headerValues},
		}).ValueInputOption("RAW").Context(ctx).Do()
		if err != nil {
			return fmt.Errorf("failed to add headers: %w", err)
		}
		nextRow = 2
	}

	// Prepare values in the order of headers
	values := make([]interface{}, len(headers))
	for i, header := range headers {
		if value, exists := row[header]; exists {
			values[i] = value
		} else {
			values[i] = ""
		}
	}

	// Add the new row
	rangeStr := fmt.Sprintf("A%d", nextRow)
	_, err = g.service.Spreadsheets.Values.Update(g.sheetID, rangeStr, &sheets.ValueRange{
		Values: [][]interface{}{values},
	}).ValueInputOption("RAW").Context(ctx).Do()

	if err != nil {
		return fmt.Errorf("failed to add row: %w", err)
	}

	return nil
}

// UpdateRow updates an existing row in the Google Sheet
func (g *GoogleSheetsProvider) UpdateRow(index int, row types.Row) error {
	ctx := context.Background()

	// Get current data to determine headers
	resp, err := g.service.Spreadsheets.Values.Get(g.sheetID, "A:ZZ").Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to get current data: %w", err)
	}

	if len(resp.Values) == 0 {
		return fmt.Errorf("sheet is empty")
	}

	// Check if index is valid (index 0 = row 2 in sheet, since row 1 is headers)
	actualRowIndex := index + 2 // +1 for headers, +1 for 1-based indexing
	if actualRowIndex > len(resp.Values) {
		return fmt.Errorf("row index %d out of range", index)
	}

	// Extract headers
	var headers []string
	for _, header := range resp.Values[0] {
		if str, ok := header.(string); ok {
			headers = append(headers, str)
		}
	}

	// Prepare values in the order of headers
	values := make([]interface{}, len(headers))
	for i, header := range headers {
		if value, exists := row[header]; exists {
			values[i] = value
		} else {
			values[i] = ""
		}
	}

	// Update the row
	rangeStr := fmt.Sprintf("A%d", actualRowIndex)
	_, err = g.service.Spreadsheets.Values.Update(g.sheetID, rangeStr, &sheets.ValueRange{
		Values: [][]interface{}{values},
	}).ValueInputOption("RAW").Context(ctx).Do()

	if err != nil {
		return fmt.Errorf("failed to update row: %w", err)
	}

	return nil
}

// GetProviderName returns the name of the provider
func (g *GoogleSheetsProvider) GetProviderName() string {
	return "Google Sheets"
}
