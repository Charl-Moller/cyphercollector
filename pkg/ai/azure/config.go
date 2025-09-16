package azure

import (
	"context"
	"fmt"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/keyvault/azsecrets"
	"github.com/sirupsen/logrus"
)

var log = logrus.New()

// AzureConfig holds Azure-specific configuration
type AzureConfig struct {
	KeyVaultURL      string
	OpenAIEndpoint   string
	OpenAIModel      string
	OpenAIAPIVersion string
	APIKey           string
}

// KeyVaultClient provides access to Azure Key Vault
type KeyVaultClient struct {
	client    *azsecrets.Client
	vaultURL  string
}

// NewKeyVaultClient creates a new Azure Key Vault client
func NewKeyVaultClient(vaultURL string) (*KeyVaultClient, error) {
	// Try Managed Identity first (for Azure VMs/App Service)
	managedCred, err := azidentity.NewManagedIdentityCredential(nil)
	if err == nil {
		client, err := azsecrets.NewClient(vaultURL, managedCred, nil)
		if err == nil {
			return &KeyVaultClient{
				client:   client,
				vaultURL: vaultURL,
			}, nil
		}
	}
	
	// Try Azure CLI credentials (for local development)
	cliCred, err := azidentity.NewAzureCLICredential(nil)
	if err == nil {
		client, err := azsecrets.NewClient(vaultURL, cliCred, nil)
		if err == nil {
			return &KeyVaultClient{
				client:   client,
				vaultURL: vaultURL,
			}, nil
		}
	}
	
	// Try environment variables (Service Principal)
	envCred, err := azidentity.NewEnvironmentCredential(nil)
	if err == nil {
		client, err := azsecrets.NewClient(vaultURL, envCred, nil)
		if err == nil {
			return &KeyVaultClient{
				client:   client,
				vaultURL: vaultURL,
			}, nil
		}
	}
	
	return nil, fmt.Errorf("failed to create Key Vault client with any authentication method")
}

// GetSecret retrieves a secret from Azure Key Vault
func (kv *KeyVaultClient) GetSecret(ctx context.Context, secretName string) (string, error) {
	resp, err := kv.client.GetSecret(ctx, secretName, "", nil)
	if err != nil {
		return "", fmt.Errorf("failed to get secret %s from Key Vault: %w", secretName, err)
	}
	
	if resp.Value == nil {
		return "", fmt.Errorf("secret %s has no value", secretName)
	}
	
	return *resp.Value, nil
}

// LoadAzureConfigWithKeyVault loads the complete Azure configuration including API key from Key Vault
func LoadAzureConfigWithKeyVault(ctx context.Context) (*AzureConfig, error) {
	config := &AzureConfig{
		KeyVaultURL:      "https://lt-hq-data-keyvault.vault.azure.net/",
		OpenAIEndpoint:   "https://charl-mfjpl825-swedencentral.openai.azure.com/",
		OpenAIModel:      "gpt-5-chat",
		OpenAIAPIVersion: "2025-01-01-preview",
	}
	
	// Override from environment if available
	if url := os.Getenv("AZURE_KEYVAULT_URL"); url != "" {
		config.KeyVaultURL = url
	}
	if endpoint := os.Getenv("AZURE_OPENAI_ENDPOINT"); endpoint != "" {
		config.OpenAIEndpoint = endpoint
	}
	if model := os.Getenv("AZURE_OPENAI_DEPLOYMENT"); model != "" {
		config.OpenAIModel = model
	}
	if version := os.Getenv("AZURE_OPENAI_API_VERSION"); version != "" {
		config.OpenAIAPIVersion = version
	}
	
	// Try to get API key from environment first (for testing/override)
	config.APIKey = os.Getenv("AZURE_OPENAI_API_KEY")
	if config.APIKey != "" {
		log.Infof("Using Azure OpenAI API key from environment variable")
		return config, nil
	}
	
	// Try to get API key from Key Vault
	log.Infof("Attempting to retrieve API key from Azure Key Vault: %s", config.KeyVaultURL)
	
	kvClient, err := NewKeyVaultClient(config.KeyVaultURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create Key Vault client: %w", err)
	}
	
	// Try to get the specific prodgpt5key secret first
	secretName := "prodgpt5key"
	apiKey, err := kvClient.GetSecret(ctx, secretName)
	if err != nil {
		log.Warnf("Failed to get secret '%s' from Key Vault: %v", secretName, err)
		
		// Fallback to try other common secret names
		fallbackSecrets := []string{"openai-api-key", "azure-openai-api-key", "AZURE-OPENAI-API-KEY"}
		for _, fallbackName := range fallbackSecrets {
			apiKey, err := kvClient.GetSecret(ctx, fallbackName)
			if err != nil {
				log.Warnf("Failed to get fallback secret '%s' from Key Vault: %v", fallbackName, err)
				continue
			}
			
			if apiKey != "" {
				config.APIKey = apiKey
				log.Infof("Successfully retrieved Azure OpenAI API key from Key Vault (fallback secret: %s)", fallbackName)
				return config, nil
			}
		}
		
		return nil, fmt.Errorf("failed to retrieve Azure OpenAI API key from Key Vault. Tried: %s and fallbacks %v", secretName, fallbackSecrets)
	}
	
	if apiKey != "" {
		config.APIKey = apiKey
		log.Infof("Successfully retrieved Azure OpenAI API key from Key Vault (secret: %s)", secretName)
		return config, nil
	}
	
	return nil, fmt.Errorf("secret '%s' exists but has no value in Key Vault", secretName)
}

// DefaultAzureConfig returns the default Azure configuration with environment fallback
func DefaultAzureConfig() *AzureConfig {
	config := &AzureConfig{
		KeyVaultURL:      "https://lt-hq-data-keyvault.vault.azure.net/",
		OpenAIEndpoint:   "https://charl-mfjpl825-swedencentral.openai.azure.com/",
		OpenAIModel:      "gpt-5-chat",
		OpenAIAPIVersion: "2025-01-01-preview",
	}
	
	// Override from environment if available
	if url := os.Getenv("AZURE_KEYVAULT_URL"); url != "" {
		config.KeyVaultURL = url
	}
	if endpoint := os.Getenv("AZURE_OPENAI_ENDPOINT"); endpoint != "" {
		config.OpenAIEndpoint = endpoint
	}
	if model := os.Getenv("AZURE_OPENAI_DEPLOYMENT"); model != "" {
		config.OpenAIModel = model
	}
	if version := os.Getenv("AZURE_OPENAI_API_VERSION"); version != "" {
		config.OpenAIAPIVersion = version
	}
	
	// Get API key from environment as fallback
	config.APIKey = os.Getenv("AZURE_OPENAI_API_KEY")
	if config.APIKey == "" {
		log.Warnf("AZURE_OPENAI_API_KEY not set in environment variables")
	}
	
	return config
}