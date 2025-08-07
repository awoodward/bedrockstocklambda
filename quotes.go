package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// StockQuote represents a stock quote response
type StockQuote struct {
	Symbol        string  `json:"symbol"`
	Price         float64 `json:"price"`
	Change        float64 `json:"change"`
	ChangePercent float64 `json:"changePercent"`
	CompanyName   string  `json:"companyName"`
	LastUpdated   string  `json:"lastUpdated"`
	Currency      string  `json:"currency"`
	MarketCap     int64   `json:"marketCap,omitempty"`
	Volume        int64   `json:"volume,omitempty"`
	PreviousClose float64 `json:"previousClose"`
	Error         string  `json:"error,omitempty"`
}

// AlphaVantageResponse represents the API response structure
type AlphaVantageResponse struct {
	GlobalQuote struct {
		Symbol           string `json:"01. symbol"`
		Open             string `json:"02. open"`
		High             string `json:"03. high"`
		Low              string `json:"04. low"`
		Price            string `json:"05. price"`
		Volume           string `json:"06. volume"`
		LatestTradingDay string `json:"07. latest trading day"`
		PreviousClose    string `json:"08. previous close"`
		Change           string `json:"09. change"`
		ChangePercent    string `json:"10. change percent"`
	} `json:"Global Quote"`
	ErrorMessage string `json:"Error Message"`
	Information  string `json:"Information"`
	Note         string `json:"Note"`
}

// ==================== STOCK QUOTE FUNCTIONS ====================

/*
func handleGetStockQuote(parameters []Parameter) map[string]interface{} {
	return map[string]interface{}{
		"body": "Simple test response",
	}
}
*/

// handleGetStockQuote handles the get_stock_quote function
func handleGetStockQuote(parameters []Parameter) map[string]interface{} {
	// Extract the symbol parameter
	symbol := extractStringParam(parameters, "symbol", "stock_symbol", "ticker")

	if symbol == "" {
		return createErrorResponse("Stock symbol is required")
	}

	// Get the stock quote
	quote, err := getStockQuote(symbol)
	if err != nil {
		log.Printf("Error getting stock quote: %v", err)
		return createErrorResponse(fmt.Sprintf("Failed to get stock quote for %s: %v", symbol, err))
	}

	// Handle API errors
	if quote.Error != "" {
		return createErrorResponse(fmt.Sprintf("API error for %s: %s", quote.Symbol, quote.Error))
	}

	// Format the response text
	changeDirection := "up"
	if quote.Change < 0 {
		changeDirection = "down"
	}

	responseText := fmt.Sprintf(
		"Stock Quote for %s (%s):\n"+
			"Current Price: $%.2f %s\n"+
			"Change: $%.2f (%.2f%%)\n"+
			"Previous Close: $%.2f\n"+
			"Last Updated: %s\n\n"+
			"The stock is %s today.",
		quote.Symbol,
		quote.CompanyName,
		quote.Price,
		quote.Currency,
		quote.Change,
		quote.ChangePercent,
		quote.PreviousClose,
		quote.LastUpdated,
		changeDirection,
	)

	return createJSONResponse(quote, responseText)
}

// getStockQuote fetches stock quote data for the given symbol
func getStockQuote(symbol string) (*StockQuote, error) {
	// Clean the symbol
	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	if symbol == "" {
		return nil, fmt.Errorf("stock symbol cannot be empty")
	}

	// Get API key from environment variable
	apiKey := os.Getenv("ALPHA_VANTAGE_API_KEY")
	if apiKey == "" {
		// For demo purposes, return mock data if no API key is provided
		return getMockStockQuote(symbol), nil
	}

	// Build API URL
	url := fmt.Sprintf("https://www.alphavantage.co/query?function=GLOBAL_QUOTE&symbol=%s&apikey=%s", symbol, apiKey)

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Make the request
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch stock data: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	// Parse JSON response
	var apiResp AlphaVantageResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	// Check for API errors
	if apiResp.ErrorMessage != "" {
		return &StockQuote{
			Symbol: symbol,
			Error:  apiResp.ErrorMessage,
		}, nil
	}

	if apiResp.Information != "" || apiResp.Note != "" {
		errorMsg := apiResp.Information
		if errorMsg == "" {
			errorMsg = apiResp.Note
		}
		return &StockQuote{
			Symbol: symbol,
			Error:  errorMsg,
		}, nil
	}

	// Convert string values to appropriate types
	quote := &StockQuote{
		Symbol:      apiResp.GlobalQuote.Symbol,
		CompanyName: symbol, // API doesn't provide company name in this endpoint
		Currency:    "USD",
		LastUpdated: apiResp.GlobalQuote.LatestTradingDay,
	}

	// Parse numeric values
	if price, err := parseFloat(apiResp.GlobalQuote.Price); err == nil {
		quote.Price = price
	}
	if change, err := parseFloat(apiResp.GlobalQuote.Change); err == nil {
		quote.Change = change
	}
	if changePercent, err := parseFloat(strings.TrimSuffix(apiResp.GlobalQuote.ChangePercent, "%")); err == nil {
		quote.ChangePercent = changePercent
	}
	if previousClose, err := parseFloat(apiResp.GlobalQuote.PreviousClose); err == nil {
		quote.PreviousClose = previousClose
	}

	return quote, nil
}

// getMockStockQuote returns mock data for demonstration purposes
func getMockStockQuote(symbol string) *StockQuote {
	mockData := map[string]*StockQuote{
		"AAPL": {
			Symbol:        "AAPL",
			Price:         175.43,
			Change:        2.15,
			ChangePercent: 1.24,
			CompanyName:   "Apple Inc.",
			LastUpdated:   time.Now().Format("2006-01-02"),
			Currency:      "USD",
			PreviousClose: 173.28,
		},
		"GOOGL": {
			Symbol:        "GOOGL",
			Price:         142.87,
			Change:        -1.23,
			ChangePercent: -0.85,
			CompanyName:   "Alphabet Inc.",
			LastUpdated:   time.Now().Format("2006-01-02"),
			Currency:      "USD",
			PreviousClose: 144.10,
		},
		"TSLA": {
			Symbol:        "TSLA",
			Price:         248.50,
			Change:        12.30,
			ChangePercent: 5.21,
			CompanyName:   "Tesla Inc.",
			LastUpdated:   time.Now().Format("2006-01-02"),
			Currency:      "USD",
			PreviousClose: 236.20,
		},
	}

	if quote, exists := mockData[symbol]; exists {
		return quote
	}

	// Return a generic mock quote for unknown symbols
	return &StockQuote{
		Symbol:        symbol,
		Price:         100.00,
		Change:        0.50,
		ChangePercent: 0.50,
		CompanyName:   fmt.Sprintf("%s Corporation", symbol),
		LastUpdated:   time.Now().Format("2006-01-02"),
		Currency:      "USD",
		PreviousClose: 99.50,
	}
}

// ==================== EXAMPLE ADDITIONAL FUNCTIONS ====================

// handleGetMultipleQuotes handles getting quotes for multiple symbols
func handleGetMultipleQuotes(parameters []Parameter) map[string]interface{} {
	// Extract symbols parameter (comma-separated)
	symbolsStr := extractStringParam(parameters, "symbols", "tickers", "stock_symbols")

	if symbolsStr == "" {
		return createErrorResponse("Symbols parameter is required (comma-separated list)")
	}

	symbols := strings.Split(symbolsStr, ",")
	var quotes []*StockQuote
	var responseLines []string

	for _, symbol := range symbols {
		symbol = strings.TrimSpace(symbol)
		if symbol == "" {
			continue
		}

		quote, err := getStockQuote(symbol)
		if err != nil {
			log.Printf("Error getting quote for %s: %v", symbol, err)
			continue
		}

		quotes = append(quotes, quote)

		if quote.Error != "" {
			responseLines = append(responseLines, fmt.Sprintf("%s: Error - %s", quote.Symbol, quote.Error))
		} else {
			responseLines = append(responseLines, fmt.Sprintf("%s: $%.2f (%.2f%%)",
				quote.Symbol, quote.Price, quote.ChangePercent))
		}
	}

	responseText := fmt.Sprintf("Multiple Stock Quotes:\n%s", strings.Join(responseLines, "\n"))

	return createJSONResponse(map[string]interface{}{
		"quotes": quotes,
		"count":  len(quotes),
	}, responseText)
}
