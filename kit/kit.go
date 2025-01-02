package kit

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Common errors
var (
	ErrEmptyPath   = errors.New("file path cannot be empty")
	ErrNilData     = errors.New("data cannot be nil")
	ErrInvalidSize = errors.New("invalid size parameter")
)

// ReadFile reads the entire contents of a file into a byte slice
func ReadFile(path string) ([]byte, error) {
	if path == "" {
		return nil, ErrEmptyPath
	}
	return os.ReadFile(path)
}

// WriteFile writes data to a file, creating it if necessary
func WriteFile(path string, data []byte, perm os.FileMode) error {
	if path == "" {
		return ErrEmptyPath
	}
	if data == nil {
		return ErrNilData
	}
	return os.WriteFile(path, data, perm)
}

// EnsureDir ensures a directory exists, creating it if necessary
func EnsureDir(path string) error {
	if path == "" {
		return ErrEmptyPath
	}
	return os.MkdirAll(path, 0755)
}

// ReadJSON reads and unmarshals JSON from a file into the provided interface
func ReadJSON(path string, v interface{}) error {
	if path == "" {
		return ErrEmptyPath
	}
	data, err := ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading JSON file: %w", err)
	}
	return json.Unmarshal(data, v)
}

// WriteJSON marshals and writes JSON to a file
func WriteJSON(path string, v interface{}, indent bool) error {
	if path == "" {
		return ErrEmptyPath
	}
	var (
		data []byte
		err  error
	)
	if indent {
		data, err = json.MarshalIndent(v, "", "  ")
	} else {
		data, err = json.Marshal(v)
	}
	if err != nil {
		return fmt.Errorf("marshaling JSON: %w", err)
	}
	return WriteFile(path, data, 0644)
}

// RandomString generates a cryptographically secure random string of the specified length
func RandomString(length int, charset string) (string, error) {
	if length <= 0 {
		return "", ErrInvalidSize
	}
	if charset == "" {
		charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	}

	b := make([]byte, length)
	maxNum := big.NewInt(int64(len(charset)))

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, maxNum)
		if err != nil {
			return "", fmt.Errorf("generating random number: %w", err)
		}
		b[i] = charset[num.Int64()]
	}

	return string(b), nil
}

// FileExists checks if a file exists and is not a directory
func FileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// DirExists checks if a directory exists
func DirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// CopyFile copies a file from src to dst
func CopyFile(src, dst string) error {
	if src == "" || dst == "" {
		return ErrEmptyPath
	}

	source, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("opening source file: %w", err)
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("creating destination file: %w", err)
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	return err
}

// ParseDuration extends time.ParseDuration to support days/weeks
func ParseExtendedDuration(s string) (time.Duration, error) {
	// Handle days
	if len(s) > 0 && s[len(s)-1] == 'd' {
		days, err := strconv.Atoi(s[:len(s)-1])
		if err != nil {
			return 0, err
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}

	// Handle weeks
	if len(s) > 0 && s[len(s)-1] == 'w' {
		weeks, err := strconv.Atoi(s[:len(s)-1])
		if err != nil {
			return 0, err
		}
		return time.Duration(weeks) * 7 * 24 * time.Hour, nil
	}

	// Default to standard duration parsing
	return time.ParseDuration(s)
}

// HumanDuration converts duration to human-readable format
func HumanDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	parts := make([]string, 0, 4)
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%d days", days))
	}
	if hours > 0 {
		parts = append(parts, fmt.Sprintf("%d hours", hours))
	}
	if minutes > 0 {
		parts = append(parts, fmt.Sprintf("%d minutes", minutes))
	}
	if seconds > 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%d seconds", seconds))
	}

	return strings.Join(parts, " ")
}

// TimeAgo returns a human-readable time difference
func TimeAgo(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		minutes := int(diff.Minutes())
		return fmt.Sprintf("%d minute%s ago", minutes, pluralize(minutes))
	case diff < 24*time.Hour:
		hours := int(diff.Hours())
		return fmt.Sprintf("%d hour%s ago", hours, pluralize(hours))
	case diff < 48*time.Hour:
		return "yesterday"
	case diff < 7*24*time.Hour:
		days := int(diff.Hours() / 24)
		return fmt.Sprintf("%d day%s ago", days, pluralize(days))
	case diff < 30*24*time.Hour:
		weeks := int(diff.Hours() / 24 / 7)
		return fmt.Sprintf("%d week%s ago", weeks, pluralize(weeks))
	default:
		months := int(diff.Hours() / 24 / 30)
		return fmt.Sprintf("%d month%s ago", months, pluralize(months))
	}
}

// Helper function for pluralization
func pluralize(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// IsValidEmail checks if string is valid email
func IsValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	match, _ := regexp.MatchString(pattern, email)
	return match
}

// SanitizeFilename removes unsafe characters from filename
func SanitizeFilename(filename string) string {
	// Replace unsafe characters with underscores
	unsafe := regexp.MustCompile(`[<>:"/\\|?*\x00-\x1F]`)
	filename = unsafe.ReplaceAllString(filename, "_")

	// Trim spaces and dots from ends
	filename = strings.Trim(filename, " .")

	// Ensure filename is not empty
	if filename == "" {
		return "_"
	}

	return filename
}

// IsValidUUID checks if string is valid UUID
func IsValidUUID(uuid string) bool {
	pattern := `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`
	match, _ := regexp.MatchString(pattern, uuid)
	return match
}

// GetFreePort finds an available TCP port
func GetFreePort() (int, error) {
	addr, err := net.ResolveTCPAddr("tcp", "localhost:0")
	if err != nil {
		return 0, err
	}

	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return 0, err
	}
	defer l.Close()

	return l.Addr().(*net.TCPAddr).Port, nil
}

// GetSystemMemory returns available/total system memory
func GetSystemMemory() (available, total uint64, err error) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Total is Alloc + Free
	total = m.Sys
	available = m.Sys - m.HeapAlloc

	return available, total, nil
}

// TruncateWords cuts string to length with ellipsis, respecting words
func TruncateWords(s string, n int) string {
	if len(s) <= n {
		return s
	}

	// Find the last space before n
	s = s[:n]
	lastSpace := strings.LastIndex(s, " ")
	if lastSpace == -1 {
		return s + "..."
	}

	return s[:lastSpace] + "..."
}

// SlugifyString creates URL-friendly slugs
func SlugifyString(s string) string {
	// Convert to lowercase
	s = strings.ToLower(s)

	// Replace special characters with hyphens
	s = regexp.MustCompile(`[^\w\s-]`).ReplaceAllString(s, "")

	// Replace spaces with hyphens
	s = regexp.MustCompile(`[\s]+`).ReplaceAllString(s, "-")

	// Remove leading/trailing hyphens
	s = strings.Trim(s, "-")

	return s
}

// Chunk splits a slice into chunks of specified size
func Chunk[T any](slice []T, size int) [][]T {
	if size <= 0 {
		return nil
	}

	length := len(slice)
	chunks := make([][]T, 0, (length+size-1)/size)

	for i := 0; i < length; i += size {
		end := i + size
		if end > length {
			end = length
		}
		chunks = append(chunks, slice[i:end])
	}

	return chunks
}

// DiffMaps returns elements that differ between two maps
func DiffMaps[K comparable, V comparable](m1, m2 map[K]V) map[K]V {
	diff := make(map[K]V)

	// Check values that are different in m1
	for k, v1 := range m1 {
		if v2, exists := m2[k]; !exists || v1 != v2 {
			diff[k] = v1
		}
	}

	// Add values that exist only in m2
	for k, v2 := range m2 {
		if _, exists := m1[k]; !exists {
			diff[k] = v2
		}
	}

	return diff
}

// SafeGet retrieves a value from a nested map structure using a path
func SafeGet(m map[string]interface{}, path string) (interface{}, bool) {
	parts := strings.Split(path, ".")
	current := m

	for i, part := range parts {
		if current == nil {
			return nil, false
		}

		if i == len(parts)-1 {
			val, exists := current[part]
			return val, exists
		}

		next, ok := current[part].(map[string]interface{})
		if !ok {
			return nil, false
		}
		current = next
	}

	return nil, false
}
