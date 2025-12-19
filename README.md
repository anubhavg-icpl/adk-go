# ADK Go - Multi-Agent AI System

A comprehensive Go-based multi-agent AI system using Google's Agent Development Kit (ADK) with Gemini.

## Features

### Multi-Agent Architecture
| Agent | Description |
|-------|-------------|
| **assistant** | Main coordinator that routes to specialists |
| **time_agent** | Real-time clock and timezone queries |
| **math_agent** | Calculator and unit conversions |
| **weather_agent** | Weather information for cities |
| **knowledge_agent** | Facts, trivia, and web search |
| **research_agent** | Parallel research across multiple domains |
| **analysis_agent** | Sequential data analysis pipeline |

### Custom Tools
| Tool | Description |
|------|-------------|
| `calculator` | Math operations: add, subtract, multiply, divide, power, sqrt, sin, cos, tan, log, abs, floor, ceil, round, mod |
| `convert_units` | Temperature (C/F/K), distance (km/miles/m/ft), weight (kg/lbs), volume (L/gal), speed (mph/kmh) |
| `get_weather` | Weather data for 12+ major cities |
| `get_random_fact` | Facts in 6 categories: science, history, nature, space, technology, general |
| `get_datetime` | Date/time with timezone support |
| `Google Search` | Real-time web search integration |

### Workflow Agents
- **Parallel Agent**: Executes sub-agents concurrently for faster research
- **Sequential Agent**: Processes data through multiple steps in order

### Built-in Features
- Session management with in-memory storage
- Callback tracing for debugging
- Multi-agent delegation and routing
- Web UI, CLI, and REST API interfaces
- Agent-to-Agent (A2A) protocol support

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
   cp .env.example .env
   # Edit .env and add your API key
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
- "What's the current time in UTC?"

### Math & Calculations
- "Calculate 25 * 17 + 89"
- "What is the square root of 144?"
- "Convert 100 kilometers to miles"
- "What is sin(45)?"
- "Calculate 17 mod 5"

### Weather
- "What's the weather in London?"
- "How hot is it in Mumbai?"
- "Compare weather in Tokyo and New York"

### Knowledge & Facts
- "Tell me a random science fact"
- "What's an interesting history fact?"
- "Search for latest news about AI"

### Multi-Agent Tasks
- "Research the current time, weather, and interesting facts about Tokyo" (uses research_agent)
- "Calculate 100 km in miles and tell me a science fact" (uses analysis_agent)

## Project Structure

```
adk-go/
├── agent.go        # Main application (670+ lines)
├── Makefile        # Build and run commands
├── .env.example    # Environment template
├── .env            # Your API key (not in repo)
├── .gitignore      # Git ignore rules
├── go.mod          # Go module definition
├── go.sum          # Dependency checksums
├── LICENSE         # MIT License
└── README.md       # This file
```

## Architecture

```
                    ┌─────────────────────────────┐
                    │     Main Coordinator        │
                    │        (assistant)          │
                    └─────────────┬───────────────┘
                                  │
        ┌─────────────────────────┼─────────────────────────┐
        │             │           │           │             │
        ▼             ▼           ▼           ▼             ▼
┌───────────┐ ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌───────────┐
│   Time    │ │   Math    │ │  Weather  │ │ Knowledge │ │  Workflow │
│   Agent   │ │   Agent   │ │   Agent   │ │   Agent   │ │  Agents   │
├───────────┤ ├───────────┤ ├───────────┤ ├───────────┤ ├───────────┤
│ - Search  │ │-Calculator│ │ - Weather │ │ - Facts   │ │- Research │
│ - DateTime│ │- Converter│ │- Converter│ │ - Search  │ │- Analysis │
└───────────┘ └───────────┘ └───────────┘ └───────────┘ └───────────┘
```

## API Endpoints

| Endpoint | Description |
|----------|-------------|
| `http://localhost:8080/ui/` | Web UI |
| `http://localhost:8080/api` | REST API |
| `http://localhost:8080/api/list-apps` | List agents |
| `http://localhost:8080/api/run` | Run agent (batch) |
| `http://localhost:8080/api/run_sse` | Run agent (streaming) |

## Command Line Options

```bash
# Show help
go run agent.go help

# Run in console mode
go run agent.go console

# Run web server with all features
go run agent.go web api webui

# Run web server with API only
go run agent.go web api

# Run web server with A2A support
go run agent.go web api a2a
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `GOOGLE_API_KEY` | Gemini API key | Required |
| `PORT` | Server port | 8080 |

## Dependencies

| Package | Purpose |
|---------|---------|
| `google.golang.org/adk` | Agent Development Kit |
| `google.golang.org/genai` | Gemini AI client |
| `github.com/joho/godotenv` | Environment loader |

## Documentation & Resources

- [ADK Documentation](https://google.github.io/adk-docs/)
- [ADK Go GitHub](https://github.com/google/adk-go)
- [ADK Go Package](https://pkg.go.dev/google.golang.org/adk)
- [Gemini API](https://ai.google.dev/)
- [Custom Tools Guide](https://google.github.io/adk-docs/tools-custom/)
- [Multi-Agent Systems](https://google.github.io/adk-docs/agents/multi-agents/)

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Author

Anubhav Gain - [@anubhavg-icpl](https://github.com/anubhavg-icpl)
