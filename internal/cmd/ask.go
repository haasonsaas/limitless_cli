package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	tea "github.com/charmbracelet/bubbletea"
	"limitless-cli/internal/config"
	"limitless-cli/internal/llm"
	"limitless-cli/internal/models"
	"limitless-cli/internal/rag"
	"limitless-cli/internal/search"
)

var (
	askJSON  bool
	askQuiet bool
)

var AskCmd = &cobra.Command{
	Use:   "ask <question>",
	Short: "Natural-language Q&A with citations",
	Long: `Ask command performs natural language question answering using your lifelogs
with proper citations.

Examples:
  limitless ask "summarize my meetings with Katalina last week"
  limitless ask "what did I promise Bob about the fundraising deck"
  limitless ask "when did I last talk to Sarah" --json`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		question := strings.Join(args, " ")
		return runAsk(question)
	},
}

func init() {
	AskCmd.Flags().BoolVar(&askJSON, "json", false, "Output in JSON format")
	AskCmd.Flags().BoolVar(&askQuiet, "quiet", false, "Run without interactive UI")
}

type askModel struct {
	question string
	status   string
	response *models.QAResponse
	complete bool
	err      error
}

type askProgressMsg string
type askCompleteMsg struct {
	response *models.QAResponse
	err      error
}

func (m askModel) Init() tea.Cmd {
	return func() tea.Msg {
		return performAsk(m.question)
	}
}

func (m askModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case askProgressMsg:
		m.status = string(msg)
		return m, nil
	case askCompleteMsg:
		m.complete = true
		m.response = msg.response
		m.err = msg.err
		return m, tea.Quit
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m askModel) View() string {
	if m.complete {
		if m.err != nil {
			return fmt.Sprintf("❌ Error: %v\n", m.err)
		}
		return "" // Output will be handled separately
	}

	return fmt.Sprintf("🤔 %s\n\nPress Ctrl+C to cancel", m.status)
}

func performAsk(question string) tea.Msg {
	cfg := config.Get()

	// Initialize search engine
	searchEngine, err := search.New(cfg.IndexPath, cfg.EmbeddingModel)
	if err != nil {
		return askCompleteMsg{err: fmt.Errorf("failed to initialize search: %w", err)}
	}
	defer searchEngine.Close()

	// Search for relevant context
	results, err := searchEngine.Search(question, 10, nil, nil)
	if err != nil {
		return askCompleteMsg{err: fmt.Errorf("search failed: %w", err)}
	}

	// Initialize LLM client
	llmClient, err := llm.New(cfg.LLMModel)
	if err != nil {
		return askCompleteMsg{err: fmt.Errorf("failed to initialize LLM: %w", err)}
	}

	// Generate answer
	response, err := llmClient.Ask(question, results)
	if err != nil {
		return askCompleteMsg{err: fmt.Errorf("LLM request failed: %w", err)}
	}

	return askCompleteMsg{response: response, err: nil}
}

func runAsk(question string) error {
	if askQuiet {
		return runAskQuiet(question)
	}

	cfg := config.Get()

	model := askModel{
		question: question,
		status:   "Searching for relevant information...",
	}

	program := tea.NewProgram(model)
	finalModel, err := program.Run()
	if err != nil {
		return err
	}

	m := finalModel.(askModel)
	if m.err != nil {
		return m.err
	}

	if m.response == nil {
		return fmt.Errorf("no response generated")
	}

	// Output the response
	if askJSON || cfg.OutputFormat == "json" {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(m.response)
	}

	// Markdown/text output
	fmt.Printf("%s\n", m.response.Answer)

	if len(m.response.Citations) > 0 {
		fmt.Printf("\n**Citations:**\n")
		for _, citation := range m.response.Citations {
			timestamp := citation.Timestamp.Format("2006-01-02 15:04")
			fmt.Printf("- %s @ %s", citation.ID, timestamp)
			if citation.Snippet != "" {
				fmt.Printf(": %s", citation.Snippet)
			}
			fmt.Printf("\n")
		}
	}

	return nil
}

func runAskQuiet(question string) error {
	cfg := config.Get()

	fmt.Printf("🤔 Analyzing question: %s\n", question)

	// Initialize search engine
	searchEngine, err := search.New(cfg.IndexPath, cfg.EmbeddingModel)
	if err != nil {
		return fmt.Errorf("failed to initialize search: %w", err)
	}
	defer searchEngine.Close()

	fmt.Printf("🔍 Searching for relevant context...\n")

	// Search for relevant context
	results, err := searchEngine.Search(question, 10, nil, nil)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	fmt.Printf("📚 Found %d relevant lifelogs\n", len(results))

	// Choose LLM service based on configuration
	var response *models.QAResponse
	if cfg.UseOllama {
		// Use Ollama RAG service
		ragService, err := rag.NewRAGService(cfg.OllamaURL, cfg.LLMModel)
		if err != nil {
			return fmt.Errorf("failed to initialize RAG service: %w", err)
		}

		fmt.Printf("🤖 Generating answer with Ollama (%s)...\n", cfg.LLMModel)
		response, err = ragService.Ask(question, results)
		if err != nil {
			return fmt.Errorf("RAG request failed: %w", err)
		}
	} else {
		// Fallback to external LLM service
		llmClient, err := llm.New(cfg.LLMModel)
		if err != nil {
			return fmt.Errorf("failed to initialize LLM: %w", err)
		}

		fmt.Printf("🤖 Generating answer with %s...\n", cfg.LLMModel)
		response, err = llmClient.Ask(question, results)
		if err != nil {
			return fmt.Errorf("LLM request failed: %w", err)
		}
	}

	// Output the response
	if askJSON || cfg.OutputFormat == "json" {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(response)
	}

	// Markdown/text output
	fmt.Printf("\n✨ Answer:\n%s\n", response.Answer)

	if len(response.Citations) > 0 {
		fmt.Printf("\n📖 **Citations:**\n")
		for _, citation := range response.Citations {
			timestamp := citation.Timestamp.Format("2006-01-02 15:04")
			fmt.Printf("- %s @ %s", citation.ID, timestamp)
			if citation.Snippet != "" {
				fmt.Printf(": %s", citation.Snippet)
			}
			fmt.Printf("\n")
		}
	}

	return nil
}
