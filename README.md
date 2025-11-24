# Neo - AI Documentation Agent

Neo is an AI-powered agent built with Google's Gemini model that specializes in finding up-to-date programming documentation and best practices. The agent uses Google Search integration to provide accurate, current information about programming topics, frameworks, and libraries.

## Features

- **Smart Documentation Search**: Finds recent official documentation and tutorials
- **Best Practices Discovery**: Identifies community-recommended approaches
- **Version Compatibility Checks**: Highlights framework and language version considerations
- **Trusted Sources**: Prioritizes official documentation, GitHub, and reputable technical blogs
- **Interactive CLI**: Easy-to-use command-line interface powered by Google's ADK

## Prerequisites

- Go 1.24.4 or later
- Google API Key for Gemini model access

## Installation

1. Clone the repository:
```bash
git clone https://github.com/your-username/agent.git
cd agent
```

2. Install dependencies:
```bash
go mod download
```

3. Get your Google API Key:
   - Visit [Google AI Studio](https://ai.google.dev/gemini-api/docs/api-key)
   - Create or sign in to your account
   - Generate a new API key

4. Configure environment variables:

Create a `.env` file in the project root:
```bash
GOOGLE_API_KEY=your-api-key-here
```

Alternatively, export the environment variable:
```bash
export GOOGLE_API_KEY="your-api-key-here"
```

## Usage

Run the agent:
```bash
go run agent.go
```

Or build and run:
```bash
go build -o neo agent.go
./neo
```

### Example Queries

Ask Virgulino about programming topics:

- "What are the best practices for creating a webhook in Go with Gin?"
- "How to implement authentication in a React application?"
- "Show me examples of goroutines and channels in Go"
- "What's the latest version of Next.js and what are the breaking changes?"

## Project Structure

```
.
├── agent.go        # Main application file
├── .env            # Environment variables (not committed)
├── go.mod          # Go module dependencies
├── go.sum          # Dependency checksums
└── README.md       # This file
```

## Configuration

The agent can be customized by modifying the `llmagent.Config` in `agent.go`:

- **Name**: Agent identifier
- **Model**: Gemini model version (default: `gemini-2.5-flash`)
- **Description**: Agent's purpose and capabilities
- **Instruction**: Detailed behavior instructions
- **Tools**: Available tools (currently: GoogleSearch)

## Dependencies

- [Google ADK](https://pkg.go.dev/google.golang.org/adk) - Agent Development Kit
- [Google Generative AI](https://pkg.go.dev/google.golang.org/genai) - Gemini model integration
- [godotenv](https://github.com/joho/godotenv) - Environment variable loader

## How It Works

1. **Initialization**: Loads environment variables and initializes the Gemini model
2. **Agent Creation**: Configures an LLM agent with specialized instructions for documentation search
3. **Tool Integration**: Connects Google Search capability to the agent
4. **Launch**: Starts an interactive CLI session for user queries
5. **Query Processing**: Analyzes user questions and searches for relevant documentation
6. **Response**: Returns curated, up-to-date information with source references

## Security Notes

- **Never commit your `.env` file** with API keys to version control
- Add `.env` to your `.gitignore` file
- Rotate API keys regularly
- Use environment variables in production environments

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is open source and available under the [MIT License](LICENSE).

## Troubleshooting

### "api key is required" error

Make sure your `.env` file exists and contains:
```
GOOGLE_API_KEY=your-actual-api-key
```

### Import errors

Run:
```bash
go mod tidy
```

### "Failed to create model" error

Verify that:
- Your API key is valid
- You have internet connectivity
- The Gemini API is accessible in your region

## Resources

- [Google Gemini API Documentation](https://ai.google.dev/docs)
- [Google ADK Documentation](https://pkg.go.dev/google.golang.org/adk)
- [Go Documentation](https://go.dev/doc/)

## Support

For issues, questions, or suggestions, please [open an issue](https://github.com/your-username/agent/issues).

---

Built with ❤️ using Go and Google Gemini
