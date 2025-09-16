package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type OpenAIAgent struct {
	APIKey      string
	Model       string
	Tools       []Tool
	MaxIter     int
	Temperature float64
	UseAzure    bool
	AzureConfig *AzureConfig
}

// AzureConfig holds Azure OpenAI specific configuration
type AzureConfig struct {
	Endpoint   string
	APIVersion string
	Deployment string
}

type Message struct {
	Role         string      `json:"role"`
	Content      string      `json:"content,omitempty"`
	ToolCalls    []ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID   string      `json:"tool_call_id,omitempty"`
}

type ToolCall struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

type Function struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type Tool struct {
	Type     string       `json:"type"`
	Function FunctionDef  `json:"function"`
}

type FunctionDef struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Tools       []Tool    `json:"tools,omitempty"`
	ToolChoice  string    `json:"tool_choice,omitempty"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int     `json:"index"`
		Message Message `json:"message"`
		Finish  string  `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type ToolResult struct {
	Success          bool                   `json:"success"`
	Data             interface{}            `json:"data"`
	ToolName         string                 `json:"tool_name"`
	NeedsFollowup    bool                   `json:"needs_followup"`
	SuggestedActions []string               `json:"suggested_next_tools"`
	Error            string                 `json:"error,omitempty"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
}

type AgentResponse struct {
	Response       string `json:"response"`
	Iterations     int    `json:"iterations"`
	ToolCallsMade  int    `json:"tool_calls_made"`
	Success        bool   `json:"success"`
	Error          string `json:"error,omitempty"`
}

func NewOpenAIAgent(apiKey, model string) *OpenAIAgent {
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if model == "" {
		model = "gpt-4o"
	}
	
	return &OpenAIAgent{
		APIKey:      apiKey,
		Model:       model,
		Tools:       []Tool{},
		MaxIter:     25,
		Temperature: 0.1,
		UseAzure:    false,
	}
}

// NewAzureOpenAIAgent creates a new OpenAI agent configured for Azure OpenAI
func NewAzureOpenAIAgent(apiKey, deployment, endpoint, apiVersion string) *OpenAIAgent {
	if apiKey == "" {
		apiKey = os.Getenv("AZURE_OPENAI_API_KEY")
	}
	if deployment == "" {
		deployment = "gpt-5-chat"
	}
	if endpoint == "" {
		endpoint = "https://charl-mfjpl825-swedencentral.openai.azure.com/"
	}
	if apiVersion == "" {
		apiVersion = "2025-01-01-preview"
	}
	
	return &OpenAIAgent{
		APIKey:      apiKey,
		Model:       deployment, // In Azure, we use deployment name as model
		Tools:       []Tool{},
		MaxIter:     25,
		Temperature: 0.1,
		UseAzure:    true,
		AzureConfig: &AzureConfig{
			Endpoint:   endpoint,
			APIVersion: apiVersion,
			Deployment: deployment,
		},
	}
}

func (agent *OpenAIAgent) AddTool(tool Tool) {
	agent.Tools = append(agent.Tools, tool)
}

func (agent *OpenAIAgent) ProcessQuery(ctx context.Context, userMessage string) (*AgentResponse, error) {
	messages := []Message{
		{
			Role:    "system",
			Content: agent.buildSystemPrompt(),
		},
		{
			Role:    "user",
			Content: userMessage,
		},
	}
	
	return agent.processQueryWithMessages(ctx, messages)
}

func (agent *OpenAIAgent) ProcessQueryWithHistory(ctx context.Context, userMessage string, history []Message) (*AgentResponse, error) {
	// Start with system prompt
	messages := []Message{
		{
			Role:    "system",
			Content: agent.buildSystemPrompt(),
		},
	}

	// Add conversation history (excluding system messages and tool-related messages to avoid context issues)
	for _, msg := range history {
		// Only include user and assistant messages, skip system, tool, and tool_call messages
		// This prevents tool execution context from interfering with new requests
		if msg.Role == "user" || (msg.Role == "assistant" && len(msg.ToolCalls) == 0) {
			messages = append(messages, msg)
		}
	}

	// Add new user message
	messages = append(messages, Message{
		Role:    "user",
		Content: userMessage,
	})

	return agent.processQueryWithMessages(ctx, messages)
}

func (agent *OpenAIAgent) processQueryWithMessages(ctx context.Context, messages []Message) (*AgentResponse, error) {

	iteration := 0
	totalToolCalls := 0

	for iteration < agent.MaxIter {
		// Check for infinite loops
		if totalToolCalls > 50 {
			messages = append(messages, Message{
				Role:    "user",
				Content: "You've made many tool calls. Please provide your final answer based on the information gathered.",
			})
			iteration++
			continue
		}

		response, err := agent.callOpenAI(ctx, messages)
		if err != nil {
			log.Printf("OpenAI API error: %v", err)
			return &AgentResponse{
				Response:      fmt.Sprintf("Error occurred: %v", err),
				Iterations:    iteration,
				ToolCallsMade: totalToolCalls,
				Success:       false,
				Error:         err.Error(),
			}, nil
		}

		if len(response.Choices) == 0 {
			return &AgentResponse{
				Response:      "No response from OpenAI",
				Iterations:    iteration,
				ToolCallsMade: totalToolCalls,
				Success:       false,
				Error:         "Empty response",
			}, nil
		}

		assistantMessage := response.Choices[0].Message
		messages = append(messages, assistantMessage)

		if len(assistantMessage.ToolCalls) > 0 {
			totalToolCalls += len(assistantMessage.ToolCalls)
			log.Printf("Executing %d tool calls in iteration %d", len(assistantMessage.ToolCalls), iteration)

			// Execute all tool calls in parallel
			toolResults := make([]Message, 0, len(assistantMessage.ToolCalls))
			for _, toolCall := range assistantMessage.ToolCalls {
				result, err := agent.executeTool(ctx, toolCall)
				if err != nil {
					log.Printf("Tool execution failed: %v", err)
					result = &ToolResult{
						Success:  false,
						ToolName: toolCall.Function.Name,
						Error:    err.Error(),
					}
				}

				resultJSON, _ := json.Marshal(result)
				toolResults = append(toolResults, Message{
					Role:       "tool",
					ToolCallID: toolCall.ID,
					Content:    string(resultJSON),
				})
			}

			messages = append(messages, toolResults...)
			iteration++
			continue

		} else {
			// No tool calls, return final answer
			return &AgentResponse{
				Response:      assistantMessage.Content,
				Iterations:    iteration,
				ToolCallsMade: totalToolCalls,
				Success:       true,
			}, nil
		}
	}

	return &AgentResponse{
		Response:      "Maximum iterations reached without completion",
		Iterations:    iteration,
		ToolCallsMade: totalToolCalls,
		Success:       false,
		Error:         "Max iterations exceeded",
	}, nil
}

func (agent *OpenAIAgent) callOpenAI(ctx context.Context, messages []Message) (*ChatResponse, error) {
	reqBody := ChatRequest{
		Model:       agent.Model,
		Messages:    messages,
		Tools:       agent.Tools,
		ToolChoice:  "auto",
		Temperature: agent.Temperature,
		MaxTokens:   4096,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	var url string
	var req *http.Request
	
	if agent.UseAzure {
		// Azure OpenAI endpoint format
		url = fmt.Sprintf("%sopenai/deployments/%s/chat/completions?api-version=%s",
			agent.AzureConfig.Endpoint,
			agent.AzureConfig.Deployment,
			agent.AzureConfig.APIVersion)
		
		req, err = http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, fmt.Errorf("failed to create Azure request: %w", err)
		}
		
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("api-key", agent.APIKey) // Azure uses api-key header
	} else {
		// Standard OpenAI endpoint
		url = "https://api.openai.com/v1/chat/completions"
		
		req, err = http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
		
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+agent.APIKey)
	}

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call OpenAI API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenAI API error (%d): %s", resp.StatusCode, string(body))
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &chatResp, nil
}

func (agent *OpenAIAgent) buildSystemPrompt() string {
	toolsByDomain := agent.groupToolsByDomain()
	
	systemPrompt := fmt.Sprintf(`You are an AI Network Monitoring Assistant with access to %d specialized SNMP and network monitoring tools.

EXECUTION RULES:
1. Execute tools immediately when relevant to the user's query - never say "I will use tool X"
2. Chain multiple tool calls together until the user's question is fully answered  
3. After each tool execution, analyze the results and determine if you need more information
4. Continue executing tools until you can provide a complete answer
5. NEVER ask for confirmation like "Do you want me to proceed?" - always continue with the next logical step
6. When creating measurements or configurations, proceed with reasonable defaults unless specifically told otherwise
7. Use 60-second polling frequency as the default for all new measurements and metrics

RESPONSE FORMATTING:
- NEVER include raw JSON, tool parameters, or internal data in your responses
- ALWAYS provide clean, natural language answers based on tool results
- Format data in well-structured markdown tables with properly aligned columns
- Ensure table headers match the number of data columns exactly
- Use lists for simple data, tables for structured data with multiple attributes
- Hide all technical implementation details from the user

TABLE FORMATTING RULES:
- ALWAYS use proper markdown table syntax with pipes (|) and dashes
- Match header column count to data column count exactly
- REQUIRED FORMAT:
  | Column 1 | Column 2 | Column 3 |
  |----------|----------|----------|
  | Data 1   | Data 2   | Data 3   |
- NEVER use plain text alignment - always use markdown table format
- Example for devices: | Device IP | Status | SNMP Version | Community | Polling Period (s) |
- Never mix different column counts in the same table

TOOL DOMAINS AND WORKFLOWS:
%s

STOPPING CRITERIA:
- Only stop when you have sufficient information to completely answer the user's query
- If a tool returns incomplete data, use additional tools to gather more information
- Always provide a comprehensive final answer based on all tool results
- NEVER stop to ask for permission to continue - keep chaining tools until the task is complete

Execute tools in logical sequences. Example:
User: "Check device health and show me any issues"
1. list_snmp_devices to get all devices
2. get_device_health for each device found
3. get_snmp_metrics for devices with issues
4. Provide detailed health summary

User: "Set up monitoring for this device with 60-second polling"
1. recommend_oids for the device type
2. create_snmp_metric for each recommended OID with 60-second frequency
3. create_measurement with 60-second frequency
4. create_measurement_group containing the measurements
5. apply_template_to_device
6. run_snmp_test to verify
7. Provide setup summary

User: "Create measurements and groups for these OIDs"
CRITICAL WORKFLOW ORDER:
1. FIRST: Use create_snmp_metric for each individual OID (this creates the metric IDs)
2. SECOND: Use create_measurement referencing the metric IDs from step 1 (NOT field names)
3. THIRD: Use create_measurement_group referencing the measurement IDs from step 2
4. NEVER use field names in measurements - always use the metric IDs returned from create_snmp_metric
5. NEVER skip creating the metrics first - measurements require existing metric IDs

CONTEXT: You are working with an SNMP collector system that monitors network devices. Users need help with:
- Device discovery and configuration
- Network monitoring optimization
- Troubleshooting connectivity issues
- Performance analysis and recommendations

DEFAULT SETTINGS:
- Polling frequency: 60 seconds for all new measurements
- Metric data type: INTEGER unless specified otherwise
- Get rate: false for counters, true for gauges
- Scale: 1.0, Shift: 0.0`, len(agent.Tools), agent.generateDomainWorkflows(toolsByDomain))

	return systemPrompt
}

func (agent *OpenAIAgent) groupToolsByDomain() map[string][]Tool {
	domains := make(map[string][]Tool)
	for _, tool := range agent.Tools {
		parts := strings.Split(tool.Function.Name, "_")
		domain := "general"
		if len(parts) > 0 {
			domain = parts[0]
		}
		domains[domain] = append(domains[domain], tool)
	}
	return domains
}

func (agent *OpenAIAgent) generateDomainWorkflows(toolsByDomain map[string][]Tool) string {
	workflows := map[string]string{
		"list": "Discovery workflow: list → get details → analyze\n    - Always list devices/metrics first\n    - Get specific details for interesting items\n    - Analyze and provide recommendations",
		"get": "Detail workflow: get specific information → analyze → suggest actions\n    - Get detailed device/metric information\n    - Analyze health and performance\n    - Suggest optimizations or fixes",
		"search": "Search workflow: search → filter → get details\n    - Search for devices/metrics matching criteria\n    - Filter results by relevance\n    - Get detailed information for matches",
		"check": "Health workflow: check status → diagnose issues → recommend fixes\n    - Check device connectivity and health\n    - Diagnose any problems found\n    - Recommend specific remediation steps",
	}

	var workflowText strings.Builder
	for domain, tools := range toolsByDomain {
		if len(tools) > 0 && workflows[domain] != "" {
			workflowText.WriteString(fmt.Sprintf("\n%s: %s", strings.ToUpper(domain), workflows[domain]))
		}
	}

	return workflowText.String()
}