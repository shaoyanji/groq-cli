package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type Client struct {
	Base   string
	APIKey string
	Client *http.Client
}

func NewClient(base, apiKey string) *Client {
	return &Client{
		Base:   strings.TrimSuffix(base, "/"),
		APIKey: apiKey,
		Client: &http.Client{Timeout: 120 * time.Second},
	}
}

func (c *Client) do(method, path string, body interface{}) ([]byte, error) {
	var buf io.Reader
	if body != nil {
		js, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		buf = bytes.NewReader(js)
	}
	url := c.Base + path
	req, err := http.NewRequest(method, url, buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return b, nil
}

func loadConfig() (base, apiKey string) {
	apiKey = os.Getenv("GROQ_API_KEY")
	if base = os.Getenv("GROQ_API_BASE"); base == "" {
		base = "https://api.groq.com/openai/v1"
	}
	return base, apiKey
}

func main() {
	root := &cobra.Command{
		Use:   "groq",
		Short: "Groq API CLI (OpenAI-compatible)",
		Long:  "Interact with Groq's OpenAI-compatible API. Configure via GROQ_API_KEY and optional GROQ_API_BASE.",
	}

	modelsCmd := &cobra.Command{
		Use:   "models",
		Short: "List available models",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("GROQ_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/models", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(modelsCmd)

	chatCmd := &cobra.Command{
		Use:   "chat [--json <json>]",
		Short: "Create a chat completion (reads stdin if --json omitted)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("GROQ_API_KEY not set")
			}
			jsonStr, _ := cmd.Flags().GetString("json")
			if jsonStr == "" {
				data, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("no JSON provided via --json or stdin")
				}
				jsonStr = string(data)
			}
			var payload interface{}
			if err := json.Unmarshal([]byte(jsonStr), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(base, apiKey)
			out, err := client.do("POST", "/chat/completions", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	chatCmd.Flags().String("json", "", "Chat completion request JSON (messages, model, etc.)")
	root.AddCommand(chatCmd)

	embeddingsCmd := &cobra.Command{
		Use:   "embeddings [--json <json>]",
		Short: "Create embeddings (reads stdin if --json omitted)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("GROQ_API_KEY not set")
			}
			jsonStr, _ := cmd.Flags().GetString("json")
			if jsonStr == "" {
				data, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("no JSON provided via --json or stdin")
				}
				jsonStr = string(data)
			}
			var payload interface{}
			if err := json.Unmarshal([]byte(jsonStr), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(base, apiKey)
			out, err := client.do("POST", "/embeddings", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	embeddingsCmd.Flags().String("json", "", "Embeddings request JSON (input, model)")
	root.AddCommand(embeddingsCmd)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}