package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/agent/workflowagents/parallelagent"
	"google.golang.org/adk/agent/workflowagents/sequentialagent"
	"google.golang.org/adk/cmd/launcher"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/session"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
	"google.golang.org/adk/tool/geminitool"
	"google.golang.org/genai"
)

// ============================================================================
// CUSTOM TOOL DEFINITIONS
// ============================================================================

// --- Calculator Tool ---
type CalculatorArgs struct {
	Operation string  `json:"operation" jsonschema_description:"The math operation: add, subtract, multiply, divide, power, sqrt, sin, cos, tan, log"`
	A         float64 `json:"a" jsonschema_description:"First number"`
	B         float64 `json:"b,omitempty" jsonschema_description:"Second number (not needed for sqrt/sin/cos/tan/log)"`
}

type CalculatorResult struct {
	Result    float64 `json:"result"`
	Operation string  `json:"operation"`
	Error     string  `json:"error,omitempty"`
}

func calculator(ctx tool.Context, args CalculatorArgs) (CalculatorResult, error) {
	var result float64
	op := strings.ToLower(args.Operation)

	switch op {
	case "add", "+":
		result = args.A + args.B
	case "subtract", "-":
		result = args.A - args.B
	case "multiply", "*", "x":
		result = args.A * args.B
	case "divide", "/":
		if args.B == 0 {
			return CalculatorResult{Error: "Division by zero"}, nil
		}
		result = args.A / args.B
	case "power", "pow", "^":
		result = math.Pow(args.A, args.B)
	case "sqrt":
		if args.A < 0 {
			return CalculatorResult{Error: "Cannot take square root of negative number"}, nil
		}
		result = math.Sqrt(args.A)
	case "sin":
		result = math.Sin(args.A * math.Pi / 180)
	case "cos":
		result = math.Cos(args.A * math.Pi / 180)
	case "tan":
		result = math.Tan(args.A * math.Pi / 180)
	case "log", "ln":
		if args.A <= 0 {
			return CalculatorResult{Error: "Cannot take log of non-positive number"}, nil
		}
		result = math.Log(args.A)
	case "log10":
		if args.A <= 0 {
			return CalculatorResult{Error: "Cannot take log of non-positive number"}, nil
		}
		result = math.Log10(args.A)
	case "abs":
		result = math.Abs(args.A)
	case "floor":
		result = math.Floor(args.A)
	case "ceil":
		result = math.Ceil(args.A)
	case "round":
		result = math.Round(args.A)
	case "mod", "%":
		result = math.Mod(args.A, args.B)
	default:
		return CalculatorResult{Error: fmt.Sprintf("Unknown operation: %s", op)}, nil
	}

	return CalculatorResult{Result: result, Operation: op}, nil
}

// --- Weather Tool (Mock) ---
type WeatherArgs struct {
	City    string `json:"city" jsonschema_description:"The city name to get weather for"`
	Country string `json:"country,omitempty" jsonschema_description:"The country code (e.g., US, UK, IN)"`
}

type WeatherResult struct {
	City        string  `json:"city"`
	Temperature float64 `json:"temperature_celsius"`
	Condition   string  `json:"condition"`
	Humidity    int     `json:"humidity_percent"`
	Wind        string  `json:"wind"`
	Timestamp   string  `json:"timestamp"`
}

func getWeather(ctx tool.Context, args WeatherArgs) (WeatherResult, error) {
	weatherData := map[string]WeatherResult{
		"tokyo":        {City: "Tokyo", Temperature: 18.5, Condition: "Partly Cloudy", Humidity: 65, Wind: "10 km/h NE"},
		"new york":     {City: "New York", Temperature: 12.3, Condition: "Sunny", Humidity: 45, Wind: "15 km/h W"},
		"london":       {City: "London", Temperature: 8.7, Condition: "Rainy", Humidity: 80, Wind: "20 km/h SW"},
		"paris":        {City: "Paris", Temperature: 14.2, Condition: "Cloudy", Humidity: 70, Wind: "12 km/h N"},
		"mumbai":       {City: "Mumbai", Temperature: 32.1, Condition: "Hot & Humid", Humidity: 85, Wind: "8 km/h SE"},
		"delhi":        {City: "Delhi", Temperature: 28.5, Condition: "Hazy", Humidity: 60, Wind: "5 km/h E"},
		"sydney":       {City: "Sydney", Temperature: 22.8, Condition: "Clear", Humidity: 55, Wind: "18 km/h NW"},
		"singapore":    {City: "Singapore", Temperature: 30.5, Condition: "Thunderstorms", Humidity: 90, Wind: "6 km/h S"},
		"dubai":        {City: "Dubai", Temperature: 35.2, Condition: "Sunny", Humidity: 40, Wind: "12 km/h N"},
		"san francisco": {City: "San Francisco", Temperature: 16.8, Condition: "Foggy", Humidity: 75, Wind: "22 km/h W"},
		"berlin":       {City: "Berlin", Temperature: 10.5, Condition: "Overcast", Humidity: 65, Wind: "14 km/h E"},
		"toronto":      {City: "Toronto", Temperature: 8.2, Condition: "Clear", Humidity: 50, Wind: "16 km/h NW"},
	}

	cityLower := strings.ToLower(args.City)
	if weather, ok := weatherData[cityLower]; ok {
		weather.Timestamp = time.Now().UTC().Format(time.RFC3339)
		return weather, nil
	}

	return WeatherResult{
		City:        args.City,
		Temperature: 20.0,
		Condition:   "Data unavailable - showing default",
		Humidity:    50,
		Wind:        "Unknown",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// --- Unit Converter Tool ---
type UnitConvertArgs struct {
	Value    float64 `json:"value" jsonschema_description:"The value to convert"`
	FromUnit string  `json:"from_unit" jsonschema_description:"Source unit (e.g., km, miles, celsius, fahrenheit, kg, pounds, meters, feet)"`
	ToUnit   string  `json:"to_unit" jsonschema_description:"Target unit"`
}

type UnitConvertResult struct {
	OriginalValue  float64 `json:"original_value"`
	FromUnit       string  `json:"from_unit"`
	ConvertedValue float64 `json:"converted_value"`
	ToUnit         string  `json:"to_unit"`
	Error          string  `json:"error,omitempty"`
}

func convertUnits(ctx tool.Context, args UnitConvertArgs) (UnitConvertResult, error) {
	from := strings.ToLower(args.FromUnit)
	to := strings.ToLower(args.ToUnit)
	value := args.Value
	var result float64

	// Temperature conversions
	if (from == "celsius" || from == "c") && (to == "fahrenheit" || to == "f") {
		result = (value * 9 / 5) + 32
	} else if (from == "fahrenheit" || from == "f") && (to == "celsius" || to == "c") {
		result = (value - 32) * 5 / 9
	} else if (from == "celsius" || from == "c") && (to == "kelvin" || to == "k") {
		result = value + 273.15
	} else if (from == "kelvin" || from == "k") && (to == "celsius" || to == "c") {
		result = value - 273.15
	// Distance conversions
	} else if (from == "km" || from == "kilometers") && (to == "miles" || to == "mi") {
		result = value * 0.621371
	} else if (from == "miles" || from == "mi") && (to == "km" || to == "kilometers") {
		result = value * 1.60934
	} else if (from == "meters" || from == "m") && (to == "feet" || to == "ft") {
		result = value * 3.28084
	} else if (from == "feet" || from == "ft") && (to == "meters" || to == "m") {
		result = value * 0.3048
	} else if (from == "inches" || from == "in") && (to == "cm" || to == "centimeters") {
		result = value * 2.54
	} else if (from == "cm" || from == "centimeters") && (to == "inches" || to == "in") {
		result = value / 2.54
	// Weight conversions
	} else if (from == "kg" || from == "kilograms") && (to == "pounds" || to == "lbs" || to == "lb") {
		result = value * 2.20462
	} else if (from == "pounds" || from == "lbs" || from == "lb") && (to == "kg" || to == "kilograms") {
		result = value * 0.453592
	} else if (from == "grams" || from == "g") && (to == "ounces" || to == "oz") {
		result = value * 0.035274
	} else if (from == "ounces" || from == "oz") && (to == "grams" || from == "g") {
		result = value * 28.3495
	// Volume conversions
	} else if (from == "liters" || from == "l") && (to == "gallons" || to == "gal") {
		result = value * 0.264172
	} else if (from == "gallons" || from == "gal") && (to == "liters" || to == "l") {
		result = value * 3.78541
	// Speed conversions
	} else if (from == "mph") && (to == "kmh" || to == "kph") {
		result = value * 1.60934
	} else if (from == "kmh" || from == "kph") && (to == "mph") {
		result = value * 0.621371
	} else {
		return UnitConvertResult{
			Error: fmt.Sprintf("Unsupported conversion from %s to %s", from, to),
		}, nil
	}

	return UnitConvertResult{
		OriginalValue:  value,
		FromUnit:       args.FromUnit,
		ConvertedValue: result,
		ToUnit:         args.ToUnit,
	}, nil
}

// --- Random Fact Tool ---
type FactArgs struct {
	Category string `json:"category,omitempty" jsonschema_description:"Category of fact: science, history, nature, space, technology, general"`
}

type FactResult struct {
	Fact     string `json:"fact"`
	Category string `json:"category"`
}

func getRandomFact(ctx tool.Context, args FactArgs) (FactResult, error) {
	facts := map[string][]string{
		"science": {
			"Honey never spoils. Archaeologists have found 3000-year-old honey in Egyptian tombs that was still edible.",
			"Octopuses have three hearts and blue blood.",
			"A day on Venus is longer than its year.",
			"Bananas are berries, but strawberries aren't.",
			"Hot water freezes faster than cold water under certain conditions (Mpemba effect).",
			"The human brain uses about 20% of the body's total energy.",
			"Diamond and graphite are both made of carbon, just arranged differently.",
		},
		"history": {
			"Cleopatra lived closer in time to the Moon landing than to the construction of the Great Pyramid.",
			"Oxford University is older than the Aztec Empire.",
			"The shortest war in history lasted 38 to 45 minutes (Anglo-Zanzibar War).",
			"Ancient Romans used urine as mouthwash due to its ammonia content.",
			"The Great Fire of London destroyed 13,200 houses but only killed 6 people.",
			"Vikings used to give kittens to new brides as essential household gifts.",
		},
		"nature": {
			"A group of flamingos is called a 'flamboyance'.",
			"Cows have best friends and get stressed when separated.",
			"Sloths can hold their breath longer than dolphins (up to 40 minutes).",
			"A snail can sleep for three years.",
			"Elephants are the only animals that can't jump.",
			"Koalas sleep up to 22 hours a day.",
			"Butterflies taste with their feet.",
		},
		"space": {
			"There are more stars in the universe than grains of sand on all of Earth's beaches.",
			"One day on Mercury lasts 59 Earth days.",
			"The footprints on the Moon will last for 100 million years.",
			"Neutron stars are so dense that a teaspoon would weigh about 6 billion tons.",
			"Space is completely silent because there's no atmosphere for sound to travel through.",
			"The largest known star, UY Scuti, could fit 5 billion suns inside it.",
		},
		"technology": {
			"The first computer virus was created in 1983 and was called the 'Elk Cloner'.",
			"The QWERTY keyboard was designed to slow typists down to prevent typewriter jams.",
			"The first email was sent by Ray Tomlinson to himself in 1971.",
			"92% of the world's currency exists only on computers.",
			"The first 1GB hard drive weighed about 550 pounds and cost $40,000.",
			"More people have mobile phones than toilets.",
		},
		"general": {
			"The inventor of the Pringles can is buried in one.",
			"A jiffy is an actual unit of time: 1/100th of a second.",
			"The shortest complete sentence in English is 'I am.'",
			"A group of porcupines is called a prickle.",
			"Nintendo was founded in 1889 as a playing card company.",
			"Honey is the only food that doesn't spoil.",
		},
	}

	category := strings.ToLower(args.Category)
	if category == "" {
		category = "general"
	}

	factList, ok := facts[category]
	if !ok {
		factList = facts["general"]
		category = "general"
	}

	index := int(time.Now().UnixNano()) % len(factList)
	return FactResult{
		Fact:     factList[index],
		Category: category,
	}, nil
}

// --- DateTime Tool ---
type DateTimeArgs struct {
	Timezone string `json:"timezone,omitempty" jsonschema_description:"Timezone name (e.g., America/New_York, Europe/London, Asia/Tokyo)"`
	Format   string `json:"format,omitempty" jsonschema_description:"Date format: full, date, time, iso"`
}

type DateTimeResult struct {
	DateTime string `json:"datetime"`
	Timezone string `json:"timezone"`
	Unix     int64  `json:"unix_timestamp"`
}

func getDateTime(ctx tool.Context, args DateTimeArgs) (DateTimeResult, error) {
	loc := time.UTC
	tzName := "UTC"

	if args.Timezone != "" {
		var err error
		loc, err = time.LoadLocation(args.Timezone)
		if err != nil {
			loc = time.UTC
			tzName = "UTC (invalid timezone provided)"
		} else {
			tzName = args.Timezone
		}
	}

	now := time.Now().In(loc)
	format := args.Format
	if format == "" {
		format = "full"
	}

	var formatted string
	switch format {
	case "date":
		formatted = now.Format("2006-01-02")
	case "time":
		formatted = now.Format("15:04:05")
	case "iso":
		formatted = now.Format(time.RFC3339)
	default:
		formatted = now.Format("Monday, January 2, 2006 at 3:04 PM MST")
	}

	return DateTimeResult{
		DateTime: formatted,
		Timezone: tzName,
		Unix:     now.Unix(),
	}, nil
}

// ============================================================================
// CALLBACK FUNCTIONS FOR TRACING
// ============================================================================

func onBeforeModel(ctx agent.CallbackContext, req *model.LLMRequest) (*model.LLMResponse, error) {
	log.Printf("[TRACE] Before Model Call - Request contains %d content parts", len(req.Contents))
	return nil, nil
}

// ============================================================================
// SESSION SERVICE FACTORY
// ============================================================================

func createSessionService() session.Service {
	log.Println("[INFO] Using in-memory session service")
	return session.InMemoryService()
}

// ============================================================================
// MAIN FUNCTION
// ============================================================================

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("[INFO] No .env file found, using system environment variables")
	}

	ctx := context.Background()

	// Create the Gemini model with API key from environment
	geminiModel, err := gemini.NewModel(ctx, "gemini-2.0-flash", &genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	})
	if err != nil {
		log.Fatalf("[ERROR] Failed to create model: %v", err)
	}

	// ========================================================================
	// CREATE CUSTOM TOOLS
	// ========================================================================

	calculatorTool, err := functiontool.New(
		functiontool.Config{
			Name:        "calculator",
			Description: "Performs mathematical calculations. Supports: add, subtract, multiply, divide, power, sqrt, sin, cos, tan, log, log10, abs, floor, ceil, round, mod. For trigonometric functions, angles are in degrees.",
		},
		calculator,
	)
	if err != nil {
		log.Fatalf("[ERROR] Failed to create calculator tool: %v", err)
	}

	weatherTool, err := functiontool.New(
		functiontool.Config{
			Name:        "get_weather",
			Description: "Gets the current weather for a specified city. Returns temperature, conditions, humidity, and wind information.",
		},
		getWeather,
	)
	if err != nil {
		log.Fatalf("[ERROR] Failed to create weather tool: %v", err)
	}

	unitConverterTool, err := functiontool.New(
		functiontool.Config{
			Name:        "convert_units",
			Description: "Converts between different units of measurement. Supports temperature (C/F/K), distance (km/miles/m/ft/in/cm), weight (kg/lbs/g/oz), volume (liters/gallons), speed (mph/kmh).",
		},
		convertUnits,
	)
	if err != nil {
		log.Fatalf("[ERROR] Failed to create unit converter tool: %v", err)
	}

	factTool, err := functiontool.New(
		functiontool.Config{
			Name:        "get_random_fact",
			Description: "Gets a random interesting fact. Categories: science, history, nature, space, technology, general.",
		},
		getRandomFact,
	)
	if err != nil {
		log.Fatalf("[ERROR] Failed to create fact tool: %v", err)
	}

	dateTimeTool, err := functiontool.New(
		functiontool.Config{
			Name:        "get_datetime",
			Description: "Gets the current date and time. Can specify timezone (e.g., America/New_York, Europe/London, Asia/Tokyo) and format (full, date, time, iso).",
		},
		getDateTime,
	)
	if err != nil {
		log.Fatalf("[ERROR] Failed to create datetime tool: %v", err)
	}

	// ========================================================================
	// CREATE SPECIALIZED AGENTS
	// ========================================================================

	// 1. Time Agent - Uses Google Search for real-time info
	timeAgent, err := llmagent.New(llmagent.Config{
		Name:        "time_agent",
		Model:       geminiModel,
		Description: "Specialist for time-related queries. Can tell the current time in any city worldwide.",
		Instruction: `You are a time specialist assistant. Your job is to:
1. Tell users the current time in any city or timezone they ask about
2. Use Google Search to find accurate, real-time information
3. Use the get_datetime tool for programmatic time access
4. Convert between timezones when asked
5. Provide information about daylight saving time when relevant

Always be precise and mention the timezone (e.g., IST, EST, PST, UTC).`,
		Tools: []tool.Tool{
			geminitool.GoogleSearch{},
			dateTimeTool,
		},
		BeforeModelCallbacks: []llmagent.BeforeModelCallback{onBeforeModel},
	})
	if err != nil {
		log.Fatalf("[ERROR] Failed to create time agent: %v", err)
	}

	// 2. Math Agent - Calculator and unit conversion
	mathAgent, err := llmagent.New(llmagent.Config{
		Name:        "math_agent",
		Model:       geminiModel,
		Description: "Specialist for mathematical calculations, unit conversions, and numerical analysis.",
		Instruction: `You are a mathematics specialist assistant. Your capabilities include:
1. Basic arithmetic (add, subtract, multiply, divide, mod)
2. Advanced math (powers, roots, trigonometry, logarithms)
3. Unit conversions (temperature, distance, weight, volume, speed)
4. Number operations (abs, floor, ceil, round)

Always show your work and explain the steps. Use the calculator tool for accurate results.
For trigonometric functions, remember the calculator uses degrees, not radians.`,
		Tools: []tool.Tool{
			calculatorTool,
			unitConverterTool,
		},
		BeforeModelCallbacks: []llmagent.BeforeModelCallback{onBeforeModel},
	})
	if err != nil {
		log.Fatalf("[ERROR] Failed to create math agent: %v", err)
	}

	// 3. Weather Agent - Weather information
	weatherAgent, err := llmagent.New(llmagent.Config{
		Name:        "weather_agent",
		Model:       geminiModel,
		Description: "Specialist for weather information and forecasts for cities around the world.",
		Instruction: `You are a weather specialist assistant. You can:
1. Provide current weather conditions for any city
2. Give temperature, humidity, and wind information
3. Offer weather-related advice (what to wear, travel considerations)
4. Compare weather between different cities

Use the get_weather tool to fetch weather data. Present the information in a friendly, easy-to-understand format.`,
		Tools: []tool.Tool{
			weatherTool,
			unitConverterTool,
		},
		BeforeModelCallbacks: []llmagent.BeforeModelCallback{onBeforeModel},
	})
	if err != nil {
		log.Fatalf("[ERROR] Failed to create weather agent: %v", err)
	}

	// 4. Knowledge Agent - Facts and general knowledge with search
	knowledgeAgent, err := llmagent.New(llmagent.Config{
		Name:        "knowledge_agent",
		Model:       geminiModel,
		Description: "Specialist for general knowledge, facts, trivia, and information lookup.",
		Instruction: `You are a knowledge specialist assistant. You can:
1. Share interesting facts about science, history, nature, space, technology
2. Answer general knowledge questions
3. Use Google Search for current events and detailed information
4. Provide educational explanations

Be engaging and informative. When sharing facts, add context to make them memorable.`,
		Tools: []tool.Tool{
			factTool,
			geminitool.GoogleSearch{},
		},
		BeforeModelCallbacks: []llmagent.BeforeModelCallback{onBeforeModel},
	})
	if err != nil {
		log.Fatalf("[ERROR] Failed to create knowledge agent: %v", err)
	}

	// 5. Research Agent - Parallel research capabilities
	researchAgent, err := parallelagent.New(parallelagent.Config{
		AgentConfig: agent.Config{
			Name:        "research_agent",
			Description: "Performs parallel research by querying multiple sources simultaneously.",
			SubAgents: []agent.Agent{
				timeAgent,
				weatherAgent,
				knowledgeAgent,
			},
		},
	})
	if err != nil {
		log.Fatalf("[ERROR] Failed to create research agent: %v", err)
	}

	// 6. Analysis Agent - Sequential analysis pipeline
	analysisAgent, err := sequentialagent.New(sequentialagent.Config{
		AgentConfig: agent.Config{
			Name:        "analysis_agent",
			Description: "Performs sequential analysis by processing data through multiple steps.",
			SubAgents: []agent.Agent{
				mathAgent,
				knowledgeAgent,
			},
		},
	})
	if err != nil {
		log.Fatalf("[ERROR] Failed to create analysis agent: %v", err)
	}

	// 7. Main Coordinator Agent - Routes to specialists
	coordinatorAgent, err := llmagent.New(llmagent.Config{
		Name:        "assistant",
		Model:       geminiModel,
		Description: "Main AI assistant that coordinates with specialist agents for various tasks.",
		Instruction: `You are a helpful AI assistant coordinator. You have access to several specialist agents:

1. **time_agent**: For time-related queries (current time, timezone conversions)
2. **math_agent**: For calculations, math problems, and unit conversions
3. **weather_agent**: For weather information in any city
4. **knowledge_agent**: For facts, trivia, and general knowledge
5. **research_agent**: For parallel research across multiple domains
6. **analysis_agent**: For sequential data analysis

For specialized tasks, delegate to the appropriate agent by transferring to them.
For general conversation or simple questions, respond directly.

Be friendly, helpful, and efficient. Always aim to provide the most accurate and useful response.`,
		SubAgents: []agent.Agent{
			timeAgent,
			mathAgent,
			weatherAgent,
			knowledgeAgent,
			researchAgent,
			analysisAgent,
		},
		BeforeModelCallbacks: []llmagent.BeforeModelCallback{onBeforeModel},
	})
	if err != nil {
		log.Fatalf("[ERROR] Failed to create coordinator agent: %v", err)
	}

	// ========================================================================
	// CONFIGURE SESSION SERVICE
	// ========================================================================

	sessionService := createSessionService()

	// ========================================================================
	// CONFIGURE LAUNCHER
	// ========================================================================

	config := &launcher.Config{
		AgentLoader:    agent.NewSingleLoader(coordinatorAgent),
		SessionService: sessionService,
	}

	// Create and execute the launcher
	l := full.NewLauncher()

	log.Println("========================================")
	log.Println("ADK Go Multi-Agent System")
	log.Println("========================================")
	log.Println("Available Agents:")
	log.Println("  - assistant (main coordinator)")
	log.Println("  - time_agent (time & timezone)")
	log.Println("  - math_agent (calculator & conversions)")
	log.Println("  - weather_agent (weather info)")
	log.Println("  - knowledge_agent (facts & search)")
	log.Println("  - research_agent (parallel research)")
	log.Println("  - analysis_agent (sequential analysis)")
	log.Println("========================================")
	log.Println("Custom Tools:")
	log.Println("  - calculator (math operations)")
	log.Println("  - convert_units (unit conversion)")
	log.Println("  - get_weather (weather data)")
	log.Println("  - get_random_fact (interesting facts)")
	log.Println("  - get_datetime (date/time info)")
	log.Println("  - Google Search (web search)")
	log.Println("========================================")

	if err = l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("[ERROR] Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
