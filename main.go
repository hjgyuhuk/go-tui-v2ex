package main

import (
	"fmt"
	"os"

	"go-tui-v2ex/config"
)

func main() {
	token := getAuthToken()
	app := NewApp(token)

	fmt.Println("=== V2EX Forum Browser ===")
	fmt.Println("Enter a node name to browse (e.g., python, go, programmer)")
	fmt.Println("Press Ctrl+C to quit")
	fmt.Println()

	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// getAuthToken retrieves the authentication token from environment, config, or user input
func getAuthToken() string {
	if token := os.Getenv("V2EX_TOKEN"); token != "" {
		return token
	}

	if token := loadTokenFromConfig(); token != "" {
		return token
	}

	return promptForToken()
}

// loadTokenFromConfig loads token from config file
func loadTokenFromConfig() string {
	cfg, err := config.LoadConfig()
	if err == nil && cfg.Token != "" {
		fmt.Println("Using token from config file.")
		return cfg.Token
	}
	return ""
}

// promptForToken prompts the user for their token
func promptForToken() string {
	fmt.Print("Enter your V2EX Personal Access Token (or press Enter to skip): ")
	var token string
	fmt.Scanln(&token)

	if token != "" {
		saveTokenToConfig(token)
	}

	return token
}

// saveTokenToConfig saves the token to config file
func saveTokenToConfig(token string) {
	cfg := &config.Config{Token: token}
	if err := config.SaveConfig(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to save token to config: %v\n", err)
	} else {
		fmt.Println("Token saved to config file.")
	}
}
