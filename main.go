package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/lambda"
)

// BedrockActionGroupRequest represents the request structure from Bedrock
type BedrockActionGroupRequest struct {
	MessageVersion          string                 `json:"messageVersion"`
	Response                BedrockResponse        `json:"response,omitempty"`
	SessionAttributes       map[string]interface{} `json:"sessionAttributes,omitempty"`
	PromptSessionAttributes map[string]interface{} `json:"promptSessionAttributes,omitempty"`

	// Alternative structures that Bedrock might use
	ActionGroup string                 `json:"actionGroup,omitempty"`
	Function    string                 `json:"function,omitempty"`
	Parameters  []Parameter            `json:"parameters,omitempty"`
	InputText   string                 `json:"inputText,omitempty"`
	ApiPath     string                 `json:"apiPath,omitempty"`
	HttpMethod  string                 `json:"httpMethod,omitempty"`
	RequestBody map[string]interface{} `json:"requestBody,omitempty"`
}

// BedrockResponse contains the response data from Bedrock
type BedrockResponse struct {
	ActionGroup string      `json:"actionGroup,omitempty"`
	Function    string      `json:"function,omitempty"`
	Parameters  []Parameter `json:"parameters,omitempty"`
}

// Parameter represents a function parameter
type Parameter struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

// BedrockActionGroupResponse represents the response structure to Bedrock
type BedrockActionGroupResponse struct {
	MessageVersion          string                 `json:"messageVersion"`
	Response                ActionGroupResponse    `json:"response"`
	SessionAttributes       map[string]interface{} `json:"sessionAttributes,omitempty"`
	PromptSessionAttributes map[string]interface{} `json:"promptSessionAttributes,omitempty"`
}

// ActionGroupResponse contains the function response
type ActionGroupResponse struct {
	ActionGroup      string           `json:"actionGroup"`
	Function         string           `json:"function"`
	FunctionResponse FunctionResponse `json:"functionResponse"`
}

// FunctionResponse contains the actual response data
type FunctionResponse struct {
	ResponseBody map[string]interface{} `json:"responseBody"`
}

// FunctionHandler represents a function that can handle a specific Bedrock action
type FunctionHandler func(parameters []Parameter) map[string]interface{}

// FunctionRegistry holds all available function handlers
var FunctionRegistry = make(map[string]FunctionHandler)

// ==================== PARAMETER EXTRACTION UTILITIES ====================

// extractStringParam extracts a string parameter by name from the parameters slice
func extractStringParam(parameters []Parameter, names ...string) string {
	for _, param := range parameters {
		for _, name := range names {
			if param.Name == name {
				return strings.TrimSpace(param.Value)
			}
		}
	}
	return ""
}

// extractFloatParam extracts a float parameter by name from the parameters slice
func extractFloatParam(parameters []Parameter, names ...string) (float64, error) {
	value := extractStringParam(parameters, names...)
	if value == "" {
		return 0, fmt.Errorf("parameter not found")
	}
	return strconv.ParseFloat(value, 64)
}

// extractIntParam extracts an int parameter by name from the parameters slice
func extractIntParam(parameters []Parameter, names ...string) (int, error) {
	value := extractStringParam(parameters, names...)
	if value == "" {
		return 0, fmt.Errorf("parameter not found")
	}
	return strconv.Atoi(value)
}

// ==================== RESPONSE UTILITIES ====================

// createTextResponse creates a standardized text response
func createTextResponse(body string) map[string]interface{} {
	return map[string]interface{}{
		"TEXT": map[string]interface{}{
			"body": body,
		},
	}
}

// createErrorResponse creates a standardized error response
func createErrorResponse(message string) map[string]interface{} {
	return createTextResponse(fmt.Sprintf("Error: %s", message))
}

// createJSONResponse creates a JSON response with both structured data and text
func createJSONResponse(data interface{}, textSummary string) map[string]interface{} {
	// For Bedrock Action Groups, stick to the simple TEXT format
	// Extra fields like applicationJson can cause issues
	return map[string]interface{}{
		"TEXT": map[string]interface{}{
			"body": textSummary,
		},
	}
}

// createSimpleResponse creates the most basic response format for Bedrock
func createSimpleResponse(body string) map[string]interface{} {
	// Even simpler format - just return the body as a string
	return map[string]interface{}{
		"body": body,
	}
}

// ==================== UTILITY FUNCTIONS ====================

// parseFloat safely parses a string to float64
func parseFloat(s string) (float64, error) {
	if s == "" {
		return 0, fmt.Errorf("empty string")
	}
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}

// ==================== MAIN HANDLER ====================

// validateResponse ensures the response meets Bedrock requirements
func validateResponse(response BedrockActionGroupResponse) error {
	if response.MessageVersion == "" {
		return fmt.Errorf("messageVersion is required")
	}

	if response.Response.FunctionResponse.ResponseBody == nil {
		return fmt.Errorf("responseBody is required")
	}

	// Check if responseBody has the expected format
	responseBody := response.Response.FunctionResponse.ResponseBody

	// Check for TEXT structure
	if textObj, exists := responseBody["TEXT"]; exists {
		if textMap, ok := textObj.(map[string]interface{}); ok {
			if body, bodyExists := textMap["body"]; !bodyExists || body == "" {
				return fmt.Errorf("TEXT response missing 'body' field or body is empty")
			}
		} else {
			return fmt.Errorf("TEXT field must be an object")
		}
		return nil // TEXT format is valid
	}

	// Check for simple body format
	if body, exists := responseBody["body"]; exists && body != "" {
		return nil // Simple body format is valid
	}

	// If neither format is found
	return fmt.Errorf("responseBody must contain either TEXT.body or body field")
}

// HandleRequest processes the Bedrock action group request
func HandleRequest(ctx context.Context, request BedrockActionGroupRequest) (BedrockActionGroupResponse, error) {
	log.Printf("=== BEDROCK ACTION GROUP REQUEST START ===")
	log.Printf("Raw request received: %+v", request)

	// Log the raw JSON for debugging
	if requestJSON, err := json.Marshal(request); err == nil {
		log.Printf("Request JSON: %s", string(requestJSON))
	} else {
		log.Printf("Error marshaling request to JSON: %v", err)
	}

	// Extract action group, function, and parameters using the extraction helper
	actionGroup, function, parameters := extractRequestData(request)

	log.Printf("Parsed - ActionGroup: '%s', Function: '%s', Parameters: %+v", actionGroup, function, parameters)

	// Initialize response structure
	response := BedrockActionGroupResponse{
		MessageVersion: request.MessageVersion,
		Response: ActionGroupResponse{
			ActionGroup: actionGroup,
			Function:    function,
		},
	}

	// Only include session attributes if they were present in the request
	if request.SessionAttributes != nil {
		response.SessionAttributes = request.SessionAttributes
	}
	if request.PromptSessionAttributes != nil {
		response.PromptSessionAttributes = request.PromptSessionAttributes
	}

	// Ensure we have a valid message version
	if response.MessageVersion == "" {
		response.MessageVersion = "1.0"
		log.Printf("Warning: No messageVersion in request, defaulting to '1.0'")
	}

	// Route to the appropriate function handler
	var responseBody map[string]interface{}
	if handler, exists := FunctionRegistry[function]; exists {
		log.Printf("Found handler for function: %s", function)
		responseBody = handler(parameters)
	} else {
		log.Printf("No handler found for function: %s", function)
		responseBody = handleUnknownFunction(function)
	}

	response.Response.FunctionResponse = FunctionResponse{
		ResponseBody: responseBody,
	}

	// Temporarily disable validation to debug
	if err := validateResponse(response); err != nil {
		log.Printf("Response validation failed: %v", err)
		// Create a fallback response
		response.Response.FunctionResponse = FunctionResponse{
			ResponseBody: createErrorResponse(fmt.Sprintf("Internal error: %v", err)),
		}
	}

	// Log the complete response before sending
	if responseJSON, err := json.Marshal(response); err == nil {
		log.Printf("Response JSON: %s", string(responseJSON))
	} else {
		log.Printf("Error marshaling response to JSON: %v", err)
		return response, fmt.Errorf("failed to marshal response: %v", err)
	}

	log.Printf("=== BEDROCK ACTION GROUP REQUEST END ===")
	return response, nil
}

// extractRequestData extracts action group, function, and parameters from the request
func extractRequestData(request BedrockActionGroupRequest) (string, string, []Parameter) {
	var actionGroup, function string
	var parameters []Parameter

	// Try to get from Response object first
	if request.Response.ActionGroup != "" {
		actionGroup = request.Response.ActionGroup
		function = request.Response.Function
		parameters = request.Response.Parameters
	} else {
		// Try to get from top-level fields
		actionGroup = request.ActionGroup
		function = request.Function
		parameters = request.Parameters
	}

	// If still empty, try to extract from apiPath
	if function == "" && request.ApiPath != "" {
		function = strings.TrimPrefix(request.ApiPath, "/")
		log.Printf("Extracted function from apiPath: %s", function)
	}

	// Try to extract parameters from requestBody if parameters array is empty
	if len(parameters) == 0 && request.RequestBody != nil {
		log.Printf("Extracting parameters from requestBody: %+v", request.RequestBody)
		for key, value := range request.RequestBody {
			if valueStr, ok := value.(string); ok {
				parameters = append(parameters, Parameter{
					Name:  key,
					Type:  "string",
					Value: valueStr,
				})
			}
		}
	}

	return actionGroup, function, parameters
}

// handleUnknownFunction handles requests for unknown functions
func handleUnknownFunction(function string) map[string]interface{} {
	log.Printf("Unknown or missing function. Received function: '%s'", function)

	// Get list of available functions
	var availableFunctions []string
	for funcName := range FunctionRegistry {
		availableFunctions = append(availableFunctions, funcName)
	}

	var errorMsg string
	if function == "" {
		errorMsg = fmt.Sprintf("No function specified in request. Available functions: %s",
			strings.Join(availableFunctions, ", "))
	} else {
		errorMsg = fmt.Sprintf("Unknown function: '%s'. Available functions: %s",
			function, strings.Join(availableFunctions, ", "))
	}

	return createErrorResponse(errorMsg)
}

// ==================== FUNCTION REGISTRATION HELPER ====================

// RegisterFunction allows easy registration of new function handlers
func RegisterFunction(name string, handler FunctionHandler) {
	FunctionRegistry[name] = handler
}

// Example of how to add a new function:
func init() {
	// Register core functions
	RegisterFunction("get_stock_quote", handleGetStockQuote)
	RegisterFunction("getStockQuote", handleGetStockQuote) // Alternative naming

	// Register additional functions
	RegisterFunction("get_multiple_quotes", handleGetMultipleQuotes)

	// You can add more functions like:
	// RegisterFunction("get_market_news", handleGetMarketNews)
	// RegisterFunction("get_company_info", handleGetCompanyInfo)
}

func main() {
	lambda.Start(HandleRequest)
}
