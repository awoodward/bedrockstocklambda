# Modular AWS Bedrock Action Group Lambda

Modular AWS Bedrock Action Group Lambda in Go with function registry system. Includes stock quote functionality via Alpha Vantage API, parameter extraction utilities, and standardized response formatting. Designed for easy addition of new functions through simple registration pattern.

## Features

- **Modular Function Registry**: Easy-to-extend architecture for adding new functions
- **Stock Quote Integration**: Real-time stock data via Alpha Vantage API with mock data fallback
- **Parameter Extraction Utilities**: Standardized helpers for extracting typed parameters
- **Response Formatting**: Consistent response structures for Bedrock compatibility
- **Comprehensive Logging**: Detailed request/response logging for debugging

## Architecture

### Function Registry System
All functions are registered in a central registry, making it simple to add new capabilities:

```go
func init() {
    RegisterFunction("get_stock_quote", handleGetStockQuote)
    RegisterFunction("get_multiple_quotes", handleGetMultipleQuotes)
    // Add your functions here
}
```

### Handler Pattern
Each function follows a consistent signature:

```go
func handleYourFunction(parameters []Parameter) map[string]interface{} {
    // Extract parameters
    param := extractStringParam(parameters, "param_name")
    
    // Your business logic
    
    // Return standardized response
    return createTextResponse("Your response")
}
```

## Available Functions

### Core Functions
- `get_stock_quote` / `getStockQuote` - Get real-time stock quote for a symbol
- `get_multiple_quotes` - Get quotes for multiple symbols (comma-separated)
- `calculate_portfolio_value` - Calculate total portfolio value from holdings

### Example Usage
```
Function: get_stock_quote
Parameters: 
- symbol: "AAPL"

Response: Current stock price, change, and market data
```

## Setup

### Prerequisites
- Go 1.19+
- AWS CLI configured
- Alpha Vantage API key (optional - uses mock data without it)

### Environment Variables
```bash
ALPHA_VANTAGE_API_KEY=your_api_key_here  # Optional
```

### Build & Deploy
```bash
# Build for AWS Lambda
GOOS=linux GOARCH=amd64 go build -o main main.go

# Create deployment package
zip lambda-deployment.zip main

# Deploy using AWS CLI
aws lambda update-function-code \
    --function-name your-function-name \
    --zip-file fileb://lambda-deployment.zip
```

### Bedrock Action Group Configuration
Ensure your OpenAPI schema matches the response format:

```yaml
responses:
  200:
    description: Successful response
    content:
      application/json:
        schema:
          type: object
          properties:
            TEXT:
              type: object
              properties:
                body:
                  type: string
```

## Adding New Functions

1. **Create your handler function**:
```go
func handleNewFunction(parameters []Parameter) map[string]interface{} {
    param1 := extractStringParam(parameters, "param1")
    param2, _ := extractFloatParam(parameters, "param2")
    
    // Your logic here
    
    return createTextResponse("Your response")
}
```

2. **Register in init()**:
```go
func init() {
    // Existing registrations...
    RegisterFunction("new_function", handleNewFunction)
}
```

3. **Deploy and test**

## Utility Functions

### Parameter Extraction
- `extractStringParam(parameters, "name1", "name2")` - Extract string parameter
- `extractFloatParam(parameters, "name")` - Extract float64 parameter  
- `extractIntParam(parameters, "name")` - Extract int parameter

### Response Creation
- `createTextResponse(body)` - Standard text response
- `createErrorResponse(message)` - Error response
- `createJSONResponse(data, summary)` - JSON data with text summary

## Mock Data

Without an Alpha Vantage API key, the system returns realistic mock data for common symbols (AAPL, GOOGL, TSLA) and generic data for others.

## Logging

Comprehensive logging includes:
- Raw request/response JSON
- Function routing decisions
- Parameter extraction
- API call results
- Error conditions

Check CloudWatch logs for detailed execution traces.

## Error Handling

The system includes robust error handling for:
- Missing or invalid parameters
- API failures and rate limits
- Malformed requests
- Unknown functions

## Contributing

1. Fork the repository
2. Create a feature branch
3. Add your function following the established patterns
4. Register your function in `init()`
5. Add tests and documentation
6. Submit a pull request

## License

MIT License - see LICENSE file for details

## Dependencies

- `github.com/aws/aws-lambda-go/lambda` - AWS Lambda runtime
- Standard Go libraries for HTTP, JSON, and time handling

## Support

For issues or questions:
1. Check CloudWatch logs for detailed error information
2. Verify your Bedrock Action Group configuration
3. Ensure IAM permissions are correctly set
4. Review the OpenAPI schema format