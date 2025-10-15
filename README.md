# Pushover CLI

A lightweight, standalone CLI tool to send push notifications via the [Pushover API](https://pushover.net/). Written in Go and compiles to a single binary with no dependencies.

## Features

- 🚀 **Lightweight**: Single binary, no runtime dependencies
- ⚡ **Fast**: Written in Go for optimal performance
- 📱 **Cross-platform**: Works on Linux, macOS, and Windows
- 🎵 **Full-featured**: Custom sounds, priority levels, URLs, and more
- 🔐 **Secure**: Uses environment variables for credentials
- 📦 **Small**: Binary is typically < 2MB

## Prerequisites

1. **Pushover Account**: Create an account at [pushover.net](https://pushover.net) ($5 one-time fee for iOS app)
2. **Go** (for building): Install from [go.dev](https://go.dev) (only needed for building, not for using the binary)

## Getting Started

Before installing the CLI, you need to set up your Pushover credentials:

### Step 1: Get Your Pushover User Key

1. Log in to [pushover.net](https://pushover.net)
2. Your **User Key** is displayed on your dashboard home page
3. Copy this key - you'll need it for `PUSHOVER_USER`

### Step 2: Create a Pushover Application

1. Go to [Create an Application/API Token](https://pushover.net/apps/build)
2. Fill in the application details:
   - **Name**: e.g., "Pushover CLI" or "Claude Code Notifications"
   - **Type**: Application
   - **Description**: Optional
   - **URL**: Optional
   - **Icon**: Optional
3. Click "Create Application"
4. Copy the **API Token/Key** - you'll need it for `PUSHOVER_TOKEN`

### Step 3: Set Environment Variables

Add these to your `~/.zshrc` or `~/.bashrc`:

```bash
export PUSHOVER_TOKEN="your_api_token_from_step_2"
export PUSHOVER_USER="your_user_key_from_step_1"
```

Then reload your shell:

```bash
source ~/.zshrc  # or ~/.bashrc
```

**Important**: You must complete this step before using the CLI tool!

## Installation

### Quick Install (Recommended)

```bash
cd ~/Development/pushover-cli
make install
```

This will:
1. Build the binary
2. Install it to `~/.local/bin/pushover`
3. Make it executable

Make sure `~/.local/bin` is in your PATH:

```bash
# Add to ~/.zshrc or ~/.bashrc
export PATH="$HOME/.local/bin:$PATH"
```

### Manual Build

```bash
cd ~/Development/pushover-cli
make build
```

The binary will be in `build/pushover`. You can copy it anywhere you like.

## Usage

### Basic Examples

```bash
# Simple message
pushover "Hello from the CLI!"

# With title
pushover "Build completed successfully" -t "CI/CD Pipeline"

# With custom sound
pushover "Deployment finished" -t "Production" -s "magic"

# High priority alert
pushover "Critical error detected!" -t "Alert" -p 1 -s "siren"

# With URL
pushover "Check this out" -t "GitHub" -u "https://github.com" --url-title "View Repo"
```

### Command Options

```
pushover <message> [options]

Options:
  -m, --message <text>      Message to send (required if not first argument)
  -t, --title <text>        Notification title
  -s, --sound <sound>       Notification sound (default: pushover)
  -p, --priority <-2..2>    Priority level (default: 0)
  -u, --url <url>           Supplementary URL
  --url-title <text>        Title for the supplementary URL
  -h, --help                Show help message
  -v, --version             Show version
```

### Priority Levels

- `-2`: No notification/alert
- `-1`: Quiet notification
- `0`: Normal priority (default)
- `1`: High priority
- `2`: Emergency (requires acknowledgment)

### Available Sounds

`pushover`, `bike`, `bugle`, `cashregister`, `classical`, `cosmic`, `falling`, `gamelan`, `incoming`, `intermission`, `magic`, `mechanical`, `pianobar`, `siren`, `spacealarm`, `tugboat`, `alien`, `climb`, `persistent`, `echo`, `updown`, `vibrate`, `none`

## Integration Examples

### Shell Scripts

```bash
#!/bin/bash

# Notify when a long-running process completes
./long-running-script.sh && pushover "Script finished!" -t "Automation"

# Error notifications
if ! ./deploy.sh; then
    pushover "Deployment failed!" -t "Error" -p 1 -s "siren"
    exit 1
fi
```

### Git Hooks

Add to `.git/hooks/post-commit`:

```bash
#!/bin/bash
pushover "New commit pushed" -t "Git" -s "bike"
```

### Claude Code Integration

Replace the curl commands in your CLAUDE.md with:

```bash
# Completion notification
pushover "Claude finished!" -t "Claude Code"

# Permission request
pushover "Claude needs permission." -t "Claude Code" -p 1
```

### Cron Jobs

```bash
# Add to crontab
0 0 * * * /path/to/backup.sh && pushover "Backup completed" -t "Cron"
```

## Building

### Available Make Targets

```bash
make help           # Show all available commands
make build          # Build for current platform
make install        # Build and install to ~/.local/bin
make clean          # Remove build artifacts
make test           # Build and send a test notification
make size           # Show binary size

# Cross-compilation
make build-linux    # Build for Linux (amd64)
make build-mac      # Build for macOS (Intel and Apple Silicon)
make build-windows  # Build for Windows (amd64)
make build-all      # Build for all platforms
```

### Manual Build Commands

```bash
# Build for current platform
go build -ldflags="-s -w" -o pushover .

# Cross-compile for other platforms
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o pushover-linux .
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o pushover-mac .
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o pushover.exe .
```

The `-ldflags="-s -w"` flags strip debug information to make the binary smaller.

## Troubleshooting

### "PUSHOVER_TOKEN and PUSHOVER_USER environment variables must be set"

You need to configure your Pushover credentials first. See the **[Getting Started](#getting-started)** section for detailed instructions on:
1. Getting your Pushover User Key
2. Creating a Pushover Application to get an API Token
3. Setting up the environment variables
4. Reloading your shell

### "command not found: pushover"

Either:
1. Your `~/.local/bin` is not in your PATH
2. You need to reload your shell after adding it to PATH
3. The binary wasn't installed correctly

Check:
```bash
# Verify the binary exists
ls -l ~/.local/bin/pushover

# Verify PATH includes ~/.local/bin
echo $PATH | grep ".local/bin"
```

### "Failed to send notification"

Check that:
1. Your API token and user key are correct
2. You have an active internet connection
3. Your Pushover account is valid and active

## Binary Size

The compiled binary is typically very small:

- Linux (amd64): ~1.8 MB
- macOS (arm64): ~1.7 MB
- Windows (amd64): ~1.9 MB

## License

MIT

## Related Links

- [Pushover API Documentation](https://pushover.net/api)
- [Go Documentation](https://go.dev/doc)
