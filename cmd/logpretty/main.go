// Logpretty prints zerolog JSON lines as readable text (tail logs/fetcher.log or pipe stdin).
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	file := flag.String("file", "logs/fetcher.log", "path to JSON log file (use - for stdin)")
	flag.Parse()

	in, closer, err := openInput(*file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "logpretty: %v\n", err)
		os.Exit(1)
	}
	defer closer()

	sc := bufio.NewScanner(in)
	const max = 1024 * 1024
	buf := make([]byte, max)
	sc.Buffer(buf, max)

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		fmt.Println(formatLine(line))
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "logpretty: read: %v\n", err)
		os.Exit(1)
	}
}

func openInput(path string) (io.Reader, func(), error) {
	if path == "-" {
		return os.Stdin, func() {}, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, func() {}, err
	}
	return f, func() { _ = f.Close() }, nil
}

func formatLine(raw string) string {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return raw
	}

	ts := formatTime(m["time"])
	lvl, _ := m["level"].(string)
	msg, _ := m["message"].(string)
	svc, _ := m["service"].(string)

	delete(m, "time")
	delete(m, "level")
	delete(m, "message")
	delete(m, "service")

	var extra string
	if len(m) > 0 {
		b, err := json.Marshal(m)
		if err == nil {
			extra = " " + string(b)
		}
	}

	prefix := ts + " "
	if svc != "" {
		prefix += "[" + svc + "] "
	}
	return fmt.Sprintf("%s%-5s %s%s", prefix, lvl, msg, extra)
}

func formatTime(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return time.Now().UTC().Format(time.RFC3339)
	case float64:
		sec, frac := math.Modf(t)
		return time.Unix(int64(sec), int64(frac*1e9)).UTC().Format(time.RFC3339)
	case json.Number:
		f, err := t.Float64()
		if err != nil {
			return "?"
		}
		sec, frac := math.Modf(f)
		return time.Unix(int64(sec), int64(frac*1e9)).UTC().Format(time.RFC3339)
	case string:
		if i, err := strconv.ParseInt(t, 10, 64); err == nil {
			return time.Unix(i, 0).UTC().Format(time.RFC3339)
		}
		return t
	default:
		return fmt.Sprint(v)
	}
}
