package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
)

const (
	pushoverAPIURL = "https://api.pushover.net/1/messages.json"
	version        = "1.0.0"
)

type PushoverResponse struct {
	Status  int      `json:"status"`
	Request string   `json:"request"`
	Errors  []string `json:"errors,omitempty"`
}

func main() {
	// Define flags
	var (
		message   = flag.String("message", "", "Message to send (required)")
		msgShort  = flag.String("m", "", "Message to send (shorthand)")
		title     = flag.String("title", "", "Notification title")
		titleS    = flag.String("t", "", "Notification title (shorthand)")
		sound     = flag.String("sound", "pushover", "Notification sound")
		soundS    = flag.String("s", "pushover", "Notification sound (shorthand)")
		priority  = flag.Int("priority", 0, "Priority level (-2 to 2)")
		priorityS = flag.Int("p", 0, "Priority level (shorthand)")
		url       = flag.String("url", "", "Supplementary URL")
		urlS      = flag.String("u", "", "Supplementary URL (shorthand)")
		urlTitle  = flag.String("url-title", "", "Title for the supplementary URL")
		showHelp  = flag.Bool("help", false, "Show help message")
		helpS     = flag.Bool("h", false, "Show help message (shorthand)")
		showVer   = flag.Bool("version", false, "Show version")
		verS      = flag.Bool("v", false, "Show version (shorthand)")
	)

	flag.Parse()

	// Handle help
	if *showHelp || *helpS {
		printHelp()
		os.Exit(0)
	}

	// Handle version
	if *showVer || *verS {
		fmt.Printf("pushover version %s\n", version)
		os.Exit(0)
	}

	// Get message from flag or positional argument
	msg := getValue(*message, *msgShort)
	if msg == "" && flag.NArg() > 0 {
		msg = flag.Arg(0)
	}

	if msg == "" {
		fmt.Fprintln(os.Stderr, "Error: Message is required")
		printHelp()
		os.Exit(1)
	}

	// Get environment variables
	token := os.Getenv("PUSHOVER_TOKEN")
	user := os.Getenv("PUSHOVER_USER")

	if token == "" || user == "" {
		fmt.Fprintln(os.Stderr, "Error: PUSHOVER_TOKEN and PUSHOVER_USER environment variables must be set")
		fmt.Fprintln(os.Stderr, "Add these to your ~/.zshrc or ~/.bashrc:")
		fmt.Fprintln(os.Stderr, `  export PUSHOVER_TOKEN="your_app_token_here"`)
		fmt.Fprintln(os.Stderr, `  export PUSHOVER_USER="your_user_key_here"`)
		os.Exit(1)
	}

	// Prepare the form data
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("token", token)
	_ = writer.WriteField("user", user)
	_ = writer.WriteField("message", msg)

	if t := getValue(*title, *titleS); t != "" {
		_ = writer.WriteField("title", t)
	}

	if s := getValue(*sound, *soundS); s != "" {
		_ = writer.WriteField("sound", s)
	}

	p := *priority
	if *priorityS != 0 {
		p = *priorityS
	}
	if p < -2 || p > 2 {
		fmt.Fprintln(os.Stderr, "Error: Priority must be between -2 and 2")
		os.Exit(1)
	}
	_ = writer.WriteField("priority", strconv.Itoa(p))

	if u := getValue(*url, *urlS); u != "" {
		_ = writer.WriteField("url", u)
	}

	if *urlTitle != "" {
		_ = writer.WriteField("url_title", *urlTitle)
	}

	writer.Close()

	// Make the request
	req, err := http.NewRequest("POST", pushoverAPIURL, body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating request: %v\n", err)
		os.Exit(1)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error sending notification: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading response: %v\n", err)
		os.Exit(1)
	}

	var pushoverResp PushoverResponse
	if err := json.Unmarshal(respBody, &pushoverResp); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing response: %v\n", err)
		os.Exit(1)
	}

	if resp.StatusCode == http.StatusOK && pushoverResp.Status == 1 {
		fmt.Println("✅ Notification sent successfully")
	} else {
		fmt.Fprintf(os.Stderr, "❌ Failed to send notification\n")
		if len(pushoverResp.Errors) > 0 {
			for _, e := range pushoverResp.Errors {
				fmt.Fprintf(os.Stderr, "  - %s\n", e)
			}
		}
		os.Exit(1)
	}
}

func getValue(long, short string) string {
	if long != "" {
		return long
	}
	return short
}

func printHelp() {
	fmt.Println(`
Pushover CLI - Send notifications via Pushover API

Usage:
  pushover <message> [options]
  pushover --help

Options:
  -m, --message <text>      Message to send (required if not first argument)
  -t, --title <text>        Notification title
  -s, --sound <sound>       Notification sound (default: pushover)
  -p, --priority <-2..2>    Priority level (default: 0)
                            -2 = no notification, -1 = quiet, 0 = normal, 1 = high, 2 = emergency
  -u, --url <url>           Supplementary URL
  --url-title <text>        Title for the supplementary URL
  -h, --help                Show this help message
  -v, --version             Show version

Examples:
  pushover "Build completed!"
  pushover "Deploy finished" -t "CI/CD" -s "magic"
  pushover "Critical alert!" -p 1 -s "siren"
  pushover "Check this out" -u "https://example.com" --url-title "Example Site"

Environment Variables:
  PUSHOVER_TOKEN            Your Pushover application token (required)
  PUSHOVER_USER             Your Pushover user key (required)

Available Sounds:
  pushover, bike, bugle, cashregister, classical, cosmic, falling, gamelan,
  incoming, intermission, magic, mechanical, pianobar, siren, spacealarm,
  tugboat, alien, climb, persistent, echo, updown, vibrate, none
`)
}
