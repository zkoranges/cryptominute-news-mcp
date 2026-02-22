# CryptoMinute News MCP Server Demo
# Run: vhs demo.tape

Output demo.gif
Output demo.mp4

Set Shell "bash"
Set FontSize 16
Set Width 1100
Set Height 650
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 35ms

# Title
Type "# CryptoMinute News MCP — AI crypto intelligence for your AI"
Enter
Sleep 2s

# Build — show Go speed + zero deps
Type "go build -o cryptominute-news-mcp . && echo 'Built in Go — zero external dependencies'"
Enter
Sleep 3s

# Start server
Type "CM_API_BASE=https://api.cryptominute.com ./cryptominute-news-mcp --protocol http &"
Enter
Sleep 2s

# Health check
Type ""
Enter
Type "# Health check"
Enter
Sleep 500ms
Type "curl -s localhost:8088/health | python3 -m json.tool"
Enter
Sleep 3s

# Initialize
Type ""
Enter
Type "# MCP protocol handshake"
Enter
Sleep 500ms
Type "curl -s -X POST localhost:8088 -d @demo/init.json | python3 -m json.tool"
Enter
Sleep 3s

# List all 8 tools
Type ""
Enter
Type "# All 8 tools registered and ready"
Enter
Sleep 500ms
Type "curl -s -X POST localhost:8088 -d @demo/list.json | python3 demo/show-tools.py"
Enter
Sleep 5s

# Show example prompts
Type ""
Enter
Type "# What your AI can now answer:"
Enter
Sleep 500ms
Type "echo '  -> What are the most significant Bitcoin news today?'"
Enter
Sleep 700ms
Type "echo '  -> Show me Reddit sentiment on Solana this week'"
Enter
Sleep 700ms
Type "echo '  -> Give me 5D narrative analytics for Ethereum'"
Enter
Sleep 700ms
Type "echo '  -> What are the top trending crypto narratives?'"
Enter
Sleep 700ms
Type "echo '  -> List all DeFi tokens with market cap above 1B'"
Enter
Sleep 700ms
Type "echo '  -> Show me the latest Telegram flash posts about BTC'"
Enter
Sleep 2s

# Closing
Type ""
Enter
Type "# github.com/zkoranges/cryptominute-news-mcp"
Enter
Type "# 8 tools | 50+ sources | AI-powered | Go | No API key needed"
Enter
Sleep 4s
