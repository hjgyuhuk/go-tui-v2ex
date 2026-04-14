# V2EX Forum Browser (TUI)

A terminal-based user interface for browsing V2EX forums using Go and tview.

## Features

- Browse topics by node/category
- View topic details with replies
- Keyboard-based navigation
- Support for V2EX API authentication via Personal Access Token

## Installation

```bash
go mod download
go build -o v2ex-browser .
```

## Usage

### First Time Setup

When you first run the application, you'll be prompted to enter your V2EX Personal Access Token. The token will be automatically saved to `~/.config/v2ex-browser/config.json` for future use.

```bash
./v2ex-browser
# You'll be prompted: Enter your V2EX Personal Access Token (or press Enter to skip):
# Token will be saved automatically
```

### Subsequent Runs

After the first run, the token is automatically loaded from the config file:

```bash
./v2ex-browser
# Uses token from ~/.config/v2ex-browser/config.json
```

### Override with Environment Variable

You can override the config token with an environment variable:

```bash
export V2EX_TOKEN=your-different-token
./v2ex-browser
```

## Configuration

The application stores configuration in:
```
~/.config/v2ex-browser/config.json
```

You can manually edit this file to change your token if needed.

## How to Get a Personal Access Token

1. Visit V2EX and go to your settings
2. Generate a Personal Access Token from the API settings
3. Use the token to authenticate with the TUI

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `Enter` | Select topic / Open |
| `Esc` | Go back |
| `q` | Quit |
| `n` | Next page |
| `p` | Previous page |
| `r` | Refresh |
| `Ctrl+C` | Quit |

## Example Nodes to Browse

- `python` - Python programming
- `go` - Go programming
- `programmer` - Programmer discussions
- `apple` - Apple products
- `问与答` - Q&A (in Chinese)

## Project Structure

```
├── api/
│   ├── client.go    # V2EX API client
│   └── models.go    # Data models
├── main.go          # Main TUI application
├── go.mod           # Go module file
└── README.md        # This file
```

## API Reference

This application uses V2EX API 2.0 Beta:
- `GET /nodes/:node_name` - Get node information
- `GET /nodes/:node_name/topics` - Get topics in a node
- `GET /topics/:topic_id` - Get topic details
- `GET /topics/:topic_id/replies` - Get topic replies

## License

MIT
