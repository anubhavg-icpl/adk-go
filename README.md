# ADK Go - Agent Development Kit

A Go-based AI agent using Google's Agent Development Kit (ADK) with Gemini.

## Features

- **Hello Time Agent**: An AI agent that tells the current time in any city using Google Search
- **Web UI**: Interactive chat interface at `http://localhost:8080/ui/`
- **REST API**: Programmatic access at `http://localhost:8080/api`

## Prerequisites

- Go 1.24.4 or later
- Google API Key (Gemini)

## Setup

1. **Clone the repository**
   ```bash
   git clone https://github.com/anubhavg-icpl/adk-go.git
   cd adk-go
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Configure API Key**

   Create a `.env` file with your Google API key:
   ```bash
   GOOGLE_API_KEY=your_api_key_here
   ```

   Get your API key from: https://aistudio.google.com/apikey

## Running the Agent

### Command Line Interface
```bash
go run agent.go
```

### Web Interface (Recommended)
```bash
go run agent.go web api webui
```

Then open http://localhost:8080/ui/ in your browser.

## Usage

Select `hello_time_agent` from the dropdown and try:
- "What time is it in Tokyo?"
- "Current time in New York"
- "What's the time in London right now?"

## Project Structure

```
adk-go/
├── agent.go      # Main agent code
├── .env          # API key configuration (not in repo)
├── .gitignore    # Git ignore rules
├── go.mod        # Go module definition
├── go.sum        # Dependency checksums
└── README.md     # This file
```

## Dependencies

- `google.golang.org/adk` - Agent Development Kit
- `google.golang.org/genai` - Gemini AI client
- `github.com/joho/godotenv` - Environment variable loader

## License

MIT
