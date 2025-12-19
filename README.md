# ADK Go - Multi-Agent AI System

A comprehensive Go-based multi-agent AI system using Google's Agent Development Kit (ADK) with Gemini.

## Features

### Multi-Agent Architecture
- **Main Coordinator (assistant)**: Routes requests to specialized agents
- **Time Agent**: Real-time clock and timezone queries via Google Search
- **Math Agent**: Calculator and unit conversions
- **Weather Agent**: Weather information for cities worldwide
- **Knowledge Agent**: Facts, trivia, and general knowledge

### Custom Tools
- **Calculator**: Supports add, subtract, multiply, divide, power, sqrt, sin, cos, tan, log, log10
- **Unit Converter**: Temperature (C/F/K), distance (km/miles/m/ft), weight (kg/lbs/g/oz)
- **Weather Lookup**: Mock weather data for major cities
- **Random Facts**: Science, history, nature, space, and general facts
- **Google Search**: Real-time web search integration

### Built-in Features
- Callback tracing for debugging
- Multi-agent delegation and routing
- Web UI for interactive chat
- CLI for command-line usage
- REST API for programmatic access

## Prerequisites

- Go 1.24.4 or later
- Google API Key (Gemini)

## Quick Start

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
   ```bash
   # Create .env file
   echo 'GOOGLE_API_KEY=your_api_key_here' > .env
   ```
   Get your API key from: https://aistudio.google.com/apikey

4. **Run the Agent**
   ```bash
   # Using Makefile (recommended)
   make web      # Start with Web UI
   make run      # Start in CLI mode

   # Or manually
   source .env && go run agent.go web api webui
   ```

5. **Open the Web UI**
   - Navigate to http://localhost:8080/ui/
   - Select "assistant" agent
   - Start chatting!

## Usage Examples

### Time Queries
- "What time is it in Tokyo?"
- "Convert 3 PM EST to IST"

### Math & Calculations
- "Calculate 25 * 17 + 89"
- "What is the square root of 144?"
- "Convert 100 kilometers to miles"
- "What is sin(45)?"

### Weather
- "What's the weather in London?"
- "How hot is it in Mumbai?"

### Knowledge & Facts
- "Tell me a random science fact"
- "What's an interesting history fact?"

## Project Structure

```
adk-go/
├── agent.go        # Main application with all agents and tools
├── Makefile        # Build and run commands
├── .env.example    # Environment template (copy to .env)
├── .env            # Your API key configuration (not in repo)
├── .gitignore      # Git ignore rules
├── go.mod          # Go module definition
├── go.sum          # Dependency checksums
├── LICENSE         # MIT License
└── README.md       # This file
```

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Main Coordinator                      │
│                      (assistant)                         │
└─────────────────────────────────────────────────────────┘
                            │
        ┌───────────────────┼───────────────────┐
        │                   │                   │
        ▼                   ▼                   ▼
┌───────────────┐  ┌───────────────┐  ┌───────────────┐
│  Time Agent   │  │  Math Agent   │  │ Weather Agent │
│ Google Search │  │  Calculator   │  │ Weather Tool  │
└───────────────┘  │ Unit Convert  │  └───────────────┘
                   └───────────────┘
        │
        ▼
┌───────────────┐
│Knowledge Agent│
│  Fact Tool    │
│ Google Search │
└───────────────┘
```

## API Endpoints

- **Web UI**: http://localhost:8080/ui/
- **API Base**: http://localhost:8080/api
- **List Apps**: http://localhost:8080/api/list-apps

## Dependencies

- `google.golang.org/adk` - Agent Development Kit
- `google.golang.org/genai` - Gemini AI client
- `github.com/joho/godotenv` - Environment variable loader

## Documentation & Resources

- [ADK Documentation](https://google.github.io/adk-docs/)
- [ADK Go GitHub](https://github.com/google/adk-go)
- [Gemini API](https://ai.google.dev/)

## License

MIT
