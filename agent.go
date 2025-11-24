// Package main implements an AI agent named "Neo" that searches for
// updated programming documentation and best practices using Google's Gemini model.
package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/cmd/launcher"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
	"google.golang.org/genai"
)

// main is the entry point for the  AI agent application.
// It initializes a Gemini-powered LLM agent configured to search for
// programming documentation and best practices.
//
// Environment Variables:
//   - GOOGLE_API_KEY: Required API key for accessing Google's Gemini model
//
// The agent provides the following capabilities:
//   - Searches for recent official documentation
//   - Finds practical examples and updated tutorials
//   - Identifies community best practices
//   - Checks framework and language version compatibility
//   - Prioritizes official and trusted sources
func main() {
	// Load environment variables from .env file
	// Ignoring errors since .env file might not exist in production
	_ = godotenv.Load()

	ctx := context.Background()

	// Initialize the Gemini 2.5 Flash model with API credentials
	// The API key is retrieved from the GOOGLE_API_KEY environment variable
	model, err := gemini.NewModel(ctx, "gemini-2.5-flash", &genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	})
	if err != nil {
		log.Fatalf("Failed to create model: %v", err)
	}

	// Create the LLM agent with specialized configuration for documentation search
	timeAgent, err := llmagent.New(llmagent.Config{
		Name:        "Neo",
		Model:       model,
		Description: "Searches for updated documentation and best practices on specific programming topics, including version compatibility information.",
		Instruction: "You are an assistant specialized in finding up-to-date technical documentation about programming. When a user requests information on a specific topic (such as 'best practices for creating a webhook in Go with Gin'), you must: 1) Search for recent official documentation, 2) Find practical examples and updated tutorials, 3) Identify community best practices, 4) Prioritize official and trusted sources (official documentation, GitHub, reputable technical blogs), 5) **Check framework and language version compatibility** and highlight any version-specific considerations or breaking changes. Always return relevant and updated information about the requested topic, including which versions of the frameworks/libraries are covered.",
		Tools: []tool.Tool{
			geminitool.GoogleSearch{},
		},
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	// Configure the launcher with the agent
	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(timeAgent),
	}

	// Initialize and execute the full launcher
	// This starts the agent and processes command-line arguments
	l := full.NewLauncher()
	if err = l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
