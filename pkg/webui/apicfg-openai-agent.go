package webui

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/go-macaron/binding"
	"github.com/toni-moreno/snmpcollector/pkg/ai/azure"
	"github.com/toni-moreno/snmpcollector/pkg/ai/openai"
	"gopkg.in/macaron.v1"
)

type OpenAIAgentAPI struct {
	agent *openai.OpenAIAgent
	sessions map[string][]openai.Message
	sessionMutex sync.RWMutex
}

type ChatRequest struct {
	Message   string `json:"message" binding:"Required"`
	SessionID string `json:"session_id,omitempty"`
}

type ChatResponse struct {
	Response       string                 `json:"response"`
	SessionID      string                 `json:"session_id"`
	Iterations     int                    `json:"iterations"`
	ToolCallsMade  int                    `json:"tool_calls_made"`
	Success        bool                   `json:"success"`
	Error          string                 `json:"error,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	Timestamp      time.Time              `json:"timestamp"`
}

func NewOpenAIAgentAPI() *OpenAIAgentAPI {
	// Try Azure OpenAI first with Key Vault integration
	useAzure := os.Getenv("USE_AZURE_OPENAI") != "false" // Default to Azure
	
	var agent *openai.OpenAIAgent
	
	if useAzure {
		// Create context for Key Vault operations
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		
		// Try to load configuration from Key Vault first
		azureConfig, err := azure.LoadAzureConfigWithKeyVault(ctx)
		if err != nil {
			log.Warnf("Failed to load configuration from Key Vault: %v", err)
			log.Infof("Falling back to environment variables for Azure OpenAI configuration")
			
			// Fall back to environment configuration
			azureConfig = azure.DefaultAzureConfig()
			if azureConfig.APIKey == "" {
				log.Errorf("No Azure OpenAI API key found in environment variables or Key Vault")
			}
		}
		
		agent = openai.NewAzureOpenAIAgent(
			azureConfig.APIKey,
			azureConfig.OpenAIModel,
			azureConfig.OpenAIEndpoint,
			azureConfig.OpenAIAPIVersion,
		)
		
		if azureConfig.APIKey != "" {
			log.Infof("Using Azure OpenAI endpoint: %s with deployment: %s", azureConfig.OpenAIEndpoint, azureConfig.OpenAIModel)
		} else {
			log.Warnf("Azure OpenAI agent created but no API key available")
		}
	} else {
		// Fall back to standard OpenAI
		apiKey := os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			log.Warnf("WARNING: OPENAI_API_KEY environment variable not set")
		}
		agent = openai.NewOpenAIAgent(apiKey, "gpt-4o")
		log.Infof("Using standard OpenAI API")
	}
	
	// Add all SNMP monitoring tools
	tools := openai.GetSNMPMonitoringTools()
	for _, tool := range tools {
		agent.AddTool(tool)
	}

	return &OpenAIAgentAPI{
		agent: agent,
		sessions: make(map[string][]openai.Message),
	}
}

func (api *OpenAIAgentAPI) chatHandler(ctx *Context, req ChatRequest) {
	if req.Message == "" {
		ctx.JSON(400, "Message is required")
		return
	}

	log.Infof("Processing OpenAI agent query: %s", req.Message)

	// Generate session ID if not provided
	sessionID := req.SessionID
	if sessionID == "" {
		sessionID = generateSessionID()
	}

	// Create context with timeout
	ctxTimeout, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// Get conversation history for this session
	api.sessionMutex.RLock()
	history, exists := api.sessions[sessionID]
	api.sessionMutex.RUnlock()

	var result *openai.AgentResponse
	var err error

	if !exists || len(history) == 0 {
		// First message in session - start fresh
		result, err = api.agent.ProcessQuery(ctxTimeout, req.Message)
	} else {
		// Continue conversation with history
		result, err = api.agent.ProcessQueryWithHistory(ctxTimeout, req.Message, history)
	}
	if err != nil {
		log.Errorf("Error processing agent query: %v", err)
		response := ChatResponse{
			Response:  "I apologize, but I encountered an error processing your request. Please try again.",
			SessionID: sessionID,
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now(),
		}
		ctx.JSON(500, response)
		return
	}

	// Store conversation history for this session
	api.sessionMutex.Lock()
	if api.sessions[sessionID] == nil {
		api.sessions[sessionID] = make([]openai.Message, 0)
	}
	// Add user message
	api.sessions[sessionID] = append(api.sessions[sessionID], openai.Message{
		Role:    "user",
		Content: req.Message,
	})
	// Add assistant response
	api.sessions[sessionID] = append(api.sessions[sessionID], openai.Message{
		Role:    "assistant",
		Content: result.Response,
	})
	api.sessionMutex.Unlock()

	response := ChatResponse{
		Response:      result.Response,
		SessionID:     sessionID,
		Iterations:    result.Iterations,
		ToolCallsMade: result.ToolCallsMade,
		Success:       result.Success,
		Error:         result.Error,
		Metadata: map[string]interface{}{
			"model":            api.agent.Model,
			"tools_available":  len(api.agent.Tools),
			"execution_time":   "variable", // Could add timing
		},
		Timestamp: time.Now(),
	}

	log.Infof("Agent response: %d iterations, %d tool calls, success: %v", 
		result.Iterations, result.ToolCallsMade, result.Success)

	ctx.JSON(200, response)
}

func (api *OpenAIAgentAPI) healthHandler(ctx *Context) {
	health := map[string]interface{}{
		"status":         "healthy",
		"agent_ready":    api.agent != nil,
		"tools_loaded":   len(api.agent.Tools),
		"model":          api.agent.Model,
		"max_iterations": api.agent.MaxIter,
		"timestamp":      time.Now(),
		"provider":       "openai",
		"has_api_key":    api.agent.APIKey != "",
	}
	
	// Add Azure-specific info if using Azure
	if api.agent.UseAzure {
		health["provider"] = "azure"
		health["azure_endpoint"] = api.agent.AzureConfig.Endpoint
		health["azure_deployment"] = api.agent.AzureConfig.Deployment
		health["azure_api_version"] = api.agent.AzureConfig.APIVersion
		health["keyvault_url"] = "https://lt-hq-data-keyvault.vault.azure.net/"
		health["auth_method"] = "Azure Key Vault (Managed Identity/CLI/Environment)"
	}

	ctx.JSON(200, health)
}

func (api *OpenAIAgentAPI) toolsHandler(ctx *Context) {
	toolInfo := make([]map[string]interface{}, 0, len(api.agent.Tools))
	for _, tool := range api.agent.Tools {
		toolInfo = append(toolInfo, map[string]interface{}{
			"name":        tool.Function.Name,
			"description": tool.Function.Description,
			"parameters":  tool.Function.Parameters,
		})
	}

	response := map[string]interface{}{
		"tools":      toolInfo,
		"tool_count": len(toolInfo),
		"timestamp":  time.Now(),
	}

	ctx.JSON(200, response)
}

func generateSessionID() string {
	nanoStr := fmt.Sprintf("%d", time.Now().UnixNano())
	if len(nanoStr) > 6 {
		nanoStr = nanoStr[len(nanoStr)-6:]
	}
	return "openai_session_" + time.Now().Format("20060102_150405") + "_" + nanoStr
}

// NewAPIOpenAIAgent register the OpenAI agent API routes
func NewAPIOpenAIAgent(m *macaron.Macaron) {
	api := NewOpenAIAgentAPI()
	bind := binding.Bind
	
	// AI Assistant endpoints
	m.Post("/api/ai/openai/chat", bind(ChatRequest{}), api.chatHandler)
	m.Get("/api/ai/openai/health", api.healthHandler)
	m.Get("/api/ai/openai/tools", api.toolsHandler)
	
	log.Infof("Registered OpenAI Agent API endpoints")
}