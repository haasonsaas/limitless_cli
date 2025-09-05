# 🧠 Limitless CLI

A command-line interface for **semantic search and conversational memory** with local RAG capabilities, built on the Limitless Developer API.

Unlike the GUI, the CLI is composable, scriptable, eval-ready, and **100% local for inference**.

## ✨ Features

🔍 **Hybrid Search**: Combines keyword matching, semantic similarity, and natural language processing
🤖 **Local RAG**: Question answering with citations using Ollama (no external LLM APIs)
🧠 **Smart Embeddings**: Local text embeddings with `nomic-embed-text`
📊 **Semantic Memory**: Vector database for contextual understanding
🎯 **Developer Ready**: JSON outputs, scriptable, automation-friendly
🔒 **Privacy First**: All data and inference stays on your machine

## 🚀 Quick Start

```bash
# Install
git clone <repository-url>
cd limitless_cli
./install.sh

# Setup
./limitless config init
./limitless config set-key <your-limitless-api-key>

# Sync your data
./limitless sync --quiet

# Install Ollama for RAG features
curl -fsSL https://ollama.ai/install.sh | sh
ollama serve
ollama pull nomic-embed-text
ollama pull llama3.2

# Generate embeddings
./limitless embed --quiet

# Ask questions!
./limitless ask "what did we discuss about the project?"
```

## 🎯 Usage

### Search & Discovery

```bash
# Keyword search
limitless search "meeting with Bob"

# Natural language queries
limitless search "what games were they discussing"

# Semantic search (requires embeddings)
limitless search "project planning discussions"
```

### AI-Powered Q&A

```bash
# Ask questions with citations
limitless ask "what did I promise about the deadline?"

# Complex queries
limitless ask "summarize my meetings this week"

# JSON output for automation
limitless ask "when did I last talk to Sarah?" --json
```

### Data Management

```bash
# Sync from Limitless API
limitless sync --quiet --since "2025-01-01"

# Generate embeddings for semantic search
limitless embed --quiet

# View specific lifelog
limitless show lifelog_456

# Check configuration
limitless config show
```

## 🏗️ Architecture

```mermaid
graph TD
    A[Limitless API] --> B[Local SQLite DB]
    B --> C[Text Processing]
    C --> D[Ollama Embeddings]
    D --> E[Vector Store]
    E --> F[Hybrid Search]
    F --> G[RAG Service]
    G --> H[Ollama LLM]
    H --> I[Q&A with Citations]

    classDef api fill:#2563eb,color:#fff
    classDef local fill:#059669,color:#fff
    classDef ai fill:#dc2626,color:#fff

    class A api
    class B,C,E,F local
    class D,G,H,I ai
```

**Key Components:**
- **Limitless API**: Fetches your lifelog data
- **SQLite**: Local storage for text and metadata
- **Vector DB**: Embeddings for semantic search
- **Ollama**: Local LLM inference (embeddings + generation)
- **RAG Pipeline**: Context-aware question answering
- **Hybrid Search**: Keyword + semantic + NLP query processing

## ⚙️ Configuration

Config file: `~/.limitless/config.yaml`

```yaml
api_key: "your-limitless-api-key"
base_url: "https://api.limitless.ai"
db_path: "~/.limitless/limitless.db"
vector_db_path: "~/.limitless/vectors.db"
embedding_model: "nomic-embed-text"
llm_model: "llama3.2"
ollama_url: "http://localhost:11434"
use_ollama: true
output_format: "text"
```

### Environment Variables

```bash
export LIMITLESS_API_KEY="your-api-key"
export LIMITLESS_BASE_URL="https://api.limitless.ai"
```

## 🔧 Installation

### Prerequisites
- Go 1.21+
- SQLite3
- [Ollama](https://ollama.ai) (for RAG features)

### Method 1: Quick Install
```bash
git clone <repository>
cd limitless_cli
./install.sh
```

### Method 2: Manual Build
```bash
go mod tidy
go build -o limitless .
# or
make build
```

### Ollama Setup
```bash
# Install Ollama
curl -fsSL https://ollama.ai/install.sh | sh

# Start service
ollama serve

# Pull required models
ollama pull nomic-embed-text  # for embeddings
ollama pull llama3.2          # for Q&A
```

## 📖 Commands

### Core Commands
- `limitless config` - Manage configuration
- `limitless sync` - Fetch data from Limitless API
- `limitless search` - Hybrid search (keyword + semantic)
- `limitless ask` - AI Q&A with citations
- `limitless embed` - Generate text embeddings
- `limitless show` - View individual lifelogs
- `limitless version` - Show version info

### Search Examples
```bash
limitless search "project planning"           # keyword search
limitless search "what games were discussed"  # NLP processing
limitless search "meeting about fundraising"  # semantic similarity
```

### Q&A Examples
```bash
limitless ask "what did I commit to?"
limitless ask "summarize today's discussions"
limitless ask "who mentioned the deadline?" --json
```

## 🎛️ Output Formats

### Text (Default)
Beautiful terminal output with emojis and formatting.

### JSON
```json
{
  "answer": "You committed to finishing the deck by Friday.",
  "citations": [
    {
      "id": "lifelog_456",
      "timestamp": "2025-01-09T15:30:00Z",
      "snippet": "I'll have the deck ready by Friday",
      "relevance_score": 0.92
    }
  ]
}
```

### Markdown
Rich formatting with links and citations.

## 🚀 Demo

Run the comprehensive demo:

```bash
./demo.sh
```

This demonstrates:
- ✅ Data sync from Limitless API
- ✅ Keyword and semantic search
- ✅ Natural language query processing
- ✅ Local embedding generation
- ✅ RAG-based question answering
- ✅ Citation and relevance scoring

## 🛠 Development

### Building
```bash
make build          # Build binary
make clean          # Clean artifacts
make install        # Install to ~/bin
```

### Testing
```bash
go test ./...       # Unit tests
./demo.sh          # Integration test
```

### Dependencies
- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI
- [SQLite](https://github.com/mattn/go-sqlite3) - Database
- [YAML](https://gopkg.in/yaml.v3) - Configuration

## 🗺️ Roadmap

### ✅ Phase 1: Core CLI
- CLI framework with Cobra
- SQLite database
- API client and sync
- Basic search and display

### ✅ Phase 2: RAG & Embeddings
- Ollama integration
- Local embeddings with nomic-embed-text
- Vector similarity search
- RAG pipeline with llama3.2
- Hybrid search (keyword + semantic)

### 🚧 Phase 3: Advanced Features
- [ ] Evaluation framework
- [ ] Performance metrics
- [ ] Advanced filtering
- [ ] Export capabilities

### 🔮 Phase 4: Integrations
- [ ] Raycast extension
- [ ] Slack bot integration
- [ ] Real-time sync
- [ ] Mobile companion

## 🔐 Privacy & Security

- **Local-first**: All inference runs on your machine
- **Data ownership**: SQLite database stays under your control
- **No external APIs**: RAG works without OpenAI/Anthropic
- **API key safety**: Never logged or exposed
- **Encrypted storage**: Planned for sensitive data

## 🤝 Contributing

1. Fork the repository
2. Create feature branch
3. Make changes with tests
4. Submit pull request

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

## 🆘 Support

- 📧 **Email**: support@limitless.ai
- 🐛 **Issues**: GitHub Issues
- 💬 **Discord**: [Community Server](https://discord.gg/limitless)

---

**Built with ❤️ using Go, Ollama, and modern CLI practices.**
