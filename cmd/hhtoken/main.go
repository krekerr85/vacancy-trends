// Command hhtoken requests an hh.ru application OAuth token (client_credentials) and
// optionally writes HH_ACCESS_TOKEN into .env in the current directory.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"hhru-parser/internal/hhclient"
)

func main() {
	writeEnv := flag.Bool("write-env", false, "update or append HH_ACCESS_TOKEN in .env (cwd)")
	envPath := flag.String("env-file", ".env", "path to env file when -write-env")
	flag.Parse()

	_ = godotenv.Load()
	ua := strings.TrimSpace(os.Getenv("HH_USER_AGENT"))
	if ua == "" {
		fmt.Fprintln(os.Stderr, "HH_USER_AGENT is required (e.g. hhru-parser/1.0 (you@mail.ru))")
		os.Exit(1)
	}
	clientID := strings.TrimSpace(os.Getenv("HH_CLIENT_ID"))
	if clientID == "" {
		clientID = strings.TrimSpace(os.Getenv("CLIENT_ID"))
	}
	clientSecret := strings.TrimSpace(os.Getenv("HH_CLIENT_SECRET"))
	if clientSecret == "" {
		clientSecret = strings.TrimSpace(os.Getenv("CLIENT_SECRET"))
	}
	if clientID == "" || clientSecret == "" {
		fmt.Fprintln(os.Stderr, "Set CLIENT_ID and CLIENT_SECRET (or HH_CLIENT_ID / HH_CLIENT_SECRET)")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	tok, expIn, err := hhclient.FetchApplicationAccessToken(ctx, ua, clientID, clientSecret)
	if err != nil {
		fmt.Fprintln(os.Stderr, "token request failed:", err)
		os.Exit(1)
	}

	if *writeEnv {
		path := *envPath
		if !filepath.IsAbs(path) {
			wd, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			path = filepath.Join(wd, path)
		}
		if err := patchEnvFile(path, tok); err != nil {
			fmt.Fprintln(os.Stderr, "write env:", err)
			os.Exit(1)
		}
		fmt.Println("Updated", path, "— HH_ACCESS_TOKEN set (expires_in:", expIn, "seconds per API)")
		return
	}

	fmt.Println("Add this to your .env (do not commit):")
	fmt.Println()
	fmt.Printf("HH_ACCESS_TOKEN=%s\n", tok)
	if expIn > 0 {
		fmt.Println()
		fmt.Println("# token lifetime from API (seconds):", expIn)
	}
	fmt.Println()
	fmt.Println("Or run: go run ./cmd/hhtoken -write-env")
}

func patchEnvFile(path, token string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	line := "HH_ACCESS_TOKEN=" + token
	re := regexp.MustCompile(`(?m)^HH_ACCESS_TOKEN=.*\r?$`)
	var out string
	if re.MatchString(string(data)) {
		out = re.ReplaceAllString(string(data), line)
	} else {
		s := string(data)
		if len(s) > 0 && !strings.HasSuffix(s, "\n") {
			s += "\n"
		}
		out = s + line + "\n"
	}
	return os.WriteFile(path, []byte(out), 0o600)
}
