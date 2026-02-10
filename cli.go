package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// cliUploadResponse mirrors the server's UploadResponse
type cliUploadResponse struct {
	Success bool   `json:"success"`
	URL     string `json:"url"`
	ID      string `json:"id"`
	Message string `json:"message,omitempty"`
}

func runCLI(args []string) {
	if len(args) == 0 {
		printCLIUsage()
		os.Exit(1)
	}

	switch args[0] {
	case "upload", "u":
		runUploadCommand(args[1:])
	case "help", "--help", "-h":
		printCLIUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", args[0])
		printCLIUsage()
		os.Exit(1)
	}
}

func printCLIUsage() {
	fmt.Println(`Uploader - File Upload Server & CLI

USAGE:
  uploader                          Start the web server
  uploader upload [flags] <files>   Upload files to a running server
  uploader help                     Show this help message

UPLOAD COMMAND:
  uploader upload [flags] <file1> [file2] ...

FLAGS:
  -s, --server <url>     Server URL (default: http://localhost:8080, or UPLOADER_URL env)
  -t, --token <token>    Upload token (default: UPLOAD_TOKEN env)
  -T, --text <content>   Upload text content instead of a file
  -e, --extension <ext>  File extension for text uploads (default: txt)
  -n, --name <name>      Custom filename for the upload
      --stdin             Read content from stdin and upload as text

EXAMPLES:
  uploader upload photo.jpg
  uploader upload -s http://myserver.com:8080 -t mytoken document.pdf
  uploader upload -T "Hello World" -e md -n greeting
  echo "some text" | uploader upload --stdin -e log
  uploader upload *.png

ENVIRONMENT VARIABLES:
  UPLOADER_URL     Default server URL (fallback: http://localhost:8080)
  UPLOAD_TOKEN     Default upload token`)
}

// parseArgs parses flags and positional arguments in any order.
// Supports: -s val, --server val, -s=val, --server=val, --stdin (bool)
func parseArgs(args []string) (flags map[string]string, boolFlags map[string]bool, positional []string) {
	flags = make(map[string]string)
	boolFlags = make(map[string]bool)

	// Boolean flags (no value expected)
	boolFlagNames := map[string]bool{"stdin": true}

	// Short-to-long flag mapping
	shortMap := map[string]string{
		"s": "server",
		"t": "token",
		"T": "text",
		"e": "extension",
		"n": "name",
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--" {
			// Everything after -- is positional
			positional = append(positional, args[i+1:]...)
			break
		}

		if strings.HasPrefix(arg, "--") {
			// Long flag: --key=val or --key val or --bool
			key := strings.TrimPrefix(arg, "--")
			if eqIdx := strings.Index(key, "="); eqIdx >= 0 {
				flags[key[:eqIdx]] = key[eqIdx+1:]
			} else if boolFlagNames[key] {
				boolFlags[key] = true
			} else if i+1 < len(args) {
				flags[key] = args[i+1]
				i++
			}
		} else if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			// Short flag: -k val or -k=val
			key := strings.TrimPrefix(arg, "-")
			if eqIdx := strings.Index(key, "="); eqIdx >= 0 {
				short := key[:eqIdx]
				if long, ok := shortMap[short]; ok {
					flags[long] = key[eqIdx+1:]
				} else {
					flags[short] = key[eqIdx+1:]
				}
			} else {
				long := key
				if mapped, ok := shortMap[key]; ok {
					long = mapped
				}
				if boolFlagNames[long] {
					boolFlags[long] = true
				} else if i+1 < len(args) {
					flags[long] = args[i+1]
					i++
				}
			}
		} else {
			positional = append(positional, arg)
		}
	}
	return
}

func runUploadCommand(args []string) {
	flags, boolFlags, positional := parseArgs(args)

	// Check for help
	if _, ok := flags["help"]; ok {
		printCLIUsage()
		return
	}
	if _, ok := boolFlags["help"]; ok {
		printCLIUsage()
		return
	}

	server := flags["server"]
	token := flags["token"]
	text := flags["text"]
	extension := flags["extension"]
	name := flags["name"]
	useStdin := boolFlags["stdin"]

	if extension == "" {
		extension = "txt"
	}

	// Resolve server URL
	if server == "" {
		server = os.Getenv("UPLOADER_URL")
	}
	if server == "" {
		server = "http://localhost:8080"
	}
	server = strings.TrimRight(server, "/")

	// Resolve token
	if token == "" {
		token = os.Getenv("UPLOAD_TOKEN")
	}
	if token == "" {
		fmt.Fprintln(os.Stderr, "Error: upload token is required. Use --token flag or set UPLOAD_TOKEN env variable.")
		os.Exit(1)
	}

	// Stdin mode
	if useStdin {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(1)
		}
		uploadText(server, token, string(data), extension, name)
		return
	}

	// Text mode
	if text != "" {
		uploadText(server, token, text, extension, name)
		return
	}

	// File mode
	if len(positional) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no files specified. Provide file paths or use --text / --stdin.")
		os.Exit(1)
	}

	exitCode := 0
	for _, filePath := range positional {
		if err := uploadFile(server, token, filePath, name); err != nil {
			fmt.Fprintf(os.Stderr, "Error uploading %s: %v\n", filePath, err)
			exitCode = 1
		}
	}
	os.Exit(exitCode)
}

func uploadFile(server, token, filePath, customName string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	// Get file info for size display
	fi, err := file.Stat()
	if err != nil {
		return fmt.Errorf("cannot stat file: %w", err)
	}

	// Build multipart form
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	// Add token field
	writer.WriteField("token", token)

	// Add file field
	filename := filepath.Base(filePath)
	if customName != "" {
		ext := filepath.Ext(filePath)
		if !strings.Contains(customName, ".") {
			customName += ext
		}
		filename = customName
	}

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return fmt.Errorf("cannot create form file: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return fmt.Errorf("cannot copy file data: %w", err)
	}

	writer.Close()

	// Send request
	url := server + "/upload/file"
	req, err := http.NewRequest("POST", url, &body)
	if err != nil {
		return fmt.Errorf("cannot create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	fmt.Printf("Uploading %s (%s)...\n", filepath.Base(filePath), formatSize(fi.Size()))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	var result cliUploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("invalid server response: %w", err)
	}

	if !result.Success {
		return fmt.Errorf("server error: %s", result.Message)
	}

	viewURL := server + result.URL
	fmt.Printf("  Success! View: %s\n", viewURL)
	return nil
}

func uploadText(server, token, content, extension, customName string) {
	payload := map[string]string{
		"content":   content,
		"extension": strings.TrimPrefix(extension, "."),
		"token":     token,
	}
	if customName != "" {
		payload["filename"] = customName
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding request: %v\n", err)
		os.Exit(1)
	}

	url := server + "/upload/text"
	fmt.Printf("Uploading text (%s)...\n", formatSize(int64(len(content))))

	resp, err := http.Post(url, "application/json", bytes.NewReader(jsonData))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: request failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var result cliUploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid server response: %v\n", err)
		os.Exit(1)
	}

	if !result.Success {
		fmt.Fprintf(os.Stderr, "Error: %s\n", result.Message)
		os.Exit(1)
	}

	viewURL := server + result.URL
	fmt.Printf("  Success! View: %s\n", viewURL)
}

func formatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d bytes", bytes)
	}
}
