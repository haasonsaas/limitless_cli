#!/bin/bash

# Comprehensive Demo Script for Limitless CLI
echo "🧠 Limitless CLI - Complete RAG + Semantic Search Demo"
echo "====================================================="
echo

# Check if binary exists
if [ ! -f "./limitless" ]; then
    echo "🔨 Building limitless binary..."
    go build -o limitless . || exit 1
    echo "✅ Binary built successfully"
    echo
fi

# Load environment variables if .env exists
if [ -f ".env" ]; then
    echo "🔧 Loading environment variables from .env..."
    # shellcheck source=/dev/null
    source .env
    echo "✅ Environment loaded"
else
    echo "⚠️  No .env file found - API key must be set manually"
fi
echo

# Show version and basic info
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📋 System Information"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Version: $(./limitless version 2>/dev/null | head -1)"
BINARY_SIZE=$(stat -f%z ./limitless 2>/dev/null | awk '{printf "%.1fMB", $1/1024/1024}')
echo "Binary: $BINARY_SIZE"
echo "Go version: $(go version 2>/dev/null | cut -d' ' -f3)"
echo

# Check Ollama availability
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🤖 Ollama Service Check"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
OLLAMA_AVAILABLE=false
if curl -s http://localhost:11434/api/tags >/dev/null 2>&1; then
    echo "✅ Ollama is running at http://localhost:11434"
    OLLAMA_AVAILABLE=true

    # Check required models
    MODELS=$(curl -s http://localhost:11434/api/tags | jq -r '.models[]?.name' 2>/dev/null)
    if echo "$MODELS" | grep -q "nomic-embed-text"; then
        echo "✅ nomic-embed-text model available"
    else
        echo "❌ nomic-embed-text model missing"
        echo "   Install with: ollama pull nomic-embed-text"
    fi

    if echo "$MODELS" | grep -q "llama3.2"; then
        echo "✅ llama3.2 model available"
    elif echo "$MODELS" | grep -q "llama3.1"; then
        echo "✅ llama3.1 model available"
    else
        echo "❌ No llama3 model found"
        echo "   Install with: ollama pull llama3.2"
    fi
else
    echo "❌ Ollama is not running!"
    echo "   Install: curl -fsSL https://ollama.ai/install.sh | sh"
    echo "   Run: ollama serve"
    echo "   Pull models: ollama pull nomic-embed-text && ollama pull llama3.2"
    echo "   🔄 Continuing demo with basic search only..."
fi
echo

# Configuration check
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "⚙️ Configuration"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
./limitless config show 2>/dev/null || echo "No configuration found - will use defaults"
echo

# Data sync check
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📊 Data Synchronization"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Check current data
LIFELOG_COUNT=$(sqlite3 ~/.limitless/limitless.db "SELECT COUNT(*) FROM lifelogs;" 2>/dev/null || echo "0")
if [ "$LIFELOG_COUNT" -gt 0 ]; then
    echo "📈 Current database: $LIFELOG_COUNT lifelogs"
    echo "   Latest: $(sqlite3 ~/.limitless/limitless.db "SELECT timestamp FROM lifelogs ORDER BY timestamp DESC LIMIT 1;" 2>/dev/null || echo 'N/A')"
    echo "   Oldest: $(sqlite3 ~/.limitless/limitless.db "SELECT timestamp FROM lifelogs ORDER BY timestamp ASC LIMIT 1;" 2>/dev/null || echo 'N/A')"
else
    echo "📥 No data found - attempting sync..."
    if [ -n "$LIMITLESS_API_KEY" ]; then
        echo "🔄 Syncing recent data..."
        timeout 60s ./limitless sync --quiet --since "2025-01-01" 2>&1 | head -10
        LIFELOG_COUNT=$(sqlite3 ~/.limitless/limitless.db "SELECT COUNT(*) FROM lifelogs;" 2>/dev/null || echo "0")
        echo "✅ Synced $LIFELOG_COUNT lifelogs"
    else
        echo "❌ No LIMITLESS_API_KEY found - cannot sync data"
        echo "   Set with: export LIMITLESS_API_KEY='your-key'"
    fi
fi
echo

# Embedding check
if [ "$OLLAMA_AVAILABLE" = true ]; then
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "🧠 Vector Embeddings"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

    VECTOR_COUNT=$(sqlite3 ~/.limitless/vectors.db "SELECT COUNT(*) FROM vectors;" 2>/dev/null || echo "0")
    if [ "$VECTOR_COUNT" -gt 0 ]; then
        echo "✅ Vector database: $VECTOR_COUNT embeddings"
        echo "   Status: Ready for semantic search"
    else
        echo "🔤 No embeddings found - generating..."
        echo "   (This may take 2-5 minutes for 100 lifelogs)"
        timeout 300s ./limitless embed --quiet 2>&1 | head -15
        VECTOR_COUNT=$(sqlite3 ~/.limitless/vectors.db "SELECT COUNT(*) FROM vectors;" 2>/dev/null || echo "0")
        echo "✅ Generated $VECTOR_COUNT embeddings"
    fi
    echo
fi

# Only run demos if we have data
if [ "$LIFELOG_COUNT" -gt 0 ]; then
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "🔍 Search Demonstrations"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

    echo "1️⃣ Basic keyword search:"
    ./limitless search "game" --limit 2
    echo

    echo "2️⃣ Natural language query:"
    ./limitless search "what video games were discussed" --limit 2
    echo

    echo "3️⃣ Phrase search with context:"
    ./limitless search "meeting discussion" --limit 2
    echo

    # RAG demonstration
    if [ "$OLLAMA_AVAILABLE" = true ] && [ "$VECTOR_COUNT" -gt 0 ]; then
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        echo "🤖 RAG Question Answering"
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

        echo "❓ Question: 'What video game were they talking about?'"
        timeout 120s ./limitless ask "what video game were they talking about?" --quiet 2>&1 | head -20
        echo

        echo "❓ Question: 'Summarize the main topics discussed'"
        timeout 120s ./limitless ask "summarize the main topics that were discussed" --quiet 2>&1 | head -15
        echo
    else
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        echo "⚠️  RAG Demo Skipped"
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        echo "Reason: Ollama not available or embeddings missing"
        echo "Setup: Install Ollama → Pull models → Run ./limitless embed"
        echo
    fi
else
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "⚠️  Demo Skipped - No Data"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "To run full demo:"
    echo "1. Set API key: export LIMITLESS_API_KEY='your-key'"
    echo "2. Sync data: ./limitless sync --quiet"
    echo "3. Install Ollama: https://ollama.ai"
    echo "4. Pull models: ollama pull nomic-embed-text && ollama pull llama3.2"
    echo "5. Generate embeddings: ./limitless embed --quiet"
    echo "6. Run demo again: ./demo.sh"
    echo
fi

# Final status
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📊 Final Status"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📁 Storage location: ~/.limitless/"
find ~/.limitless/ -name "*.db" -o -name "*.yaml" 2>/dev/null | while read -r file; do
    size=$(stat -f%z "$file" 2>/dev/null | awk '{printf "%.1fMB", $1/1024/1024}' 2>/dev/null)
    basename_file=$(basename "$file")
    echo "   $basename_file: $size"
done || echo "   (No data files found)"
echo
echo "🏆 Features demonstrated:"
echo "   ✓ CLI interface and configuration"
echo "   ✓ Data sync from Limitless API"
if [ "$LIFELOG_COUNT" -gt 0 ]; then
    echo "   ✓ Keyword search with intelligent processing"
    echo "   ✓ Natural language query handling"
fi
if [ "$OLLAMA_AVAILABLE" = true ] && [ "$VECTOR_COUNT" -gt 0 ]; then
    echo "   ✓ Semantic search with embeddings"
    echo "   ✓ RAG-based question answering"
    echo "   ✓ Local inference (no external LLM APIs)"
fi
echo

echo "🚀 Quick Start Commands:"
echo "   ./limitless config show              # Check configuration"
echo "   ./limitless sync --quiet             # Sync your data"
echo "   ./limitless search 'your query'      # Search lifelogs"
if [ "$OLLAMA_AVAILABLE" = true ]; then
    echo "   ./limitless embed --quiet            # Generate embeddings"
    echo "   ./limitless ask 'your question'      # Ask questions"
fi
echo
echo "✅ Demo Complete!"
