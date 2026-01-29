package context

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Collector collects context from various sources
type Collector struct {
	config Config
}

// Config for context collection
type Config struct {
	Git   GitConfig
	Files FileConfig
	Env   EnvConfig
}

// GitConfig for git context
type GitConfig struct {
	Enabled       bool
	Include       []string
	Exclude       []string
	MaxDiffLines  int
	IncludeHistory int
}

// FileConfig for file context
type FileConfig struct {
	Include []string
	Exclude []string
	MaxSize int64 // in bytes
}

// EnvConfig for environment variables
type EnvConfig struct {
	Load   []string
	Expose []string
}

// Context is the collected workflow context
type Context struct {
	Git   GitContext
	Files map[string]string
	Env   map[string]string
}

// GitContext holds git information
type GitContext struct {
	IsRepo     bool
	Branch     string
	Commit     string
	Diff       string
	Status     string
	History    []Commit
}

// Commit represents a git commit
type Commit struct {
	Hash    string
	Message string
	Author  string
	Date    string
}

// NewCollector creates a new context collector
func NewCollector(cfg Config) *Collector {
	return &Collector{config: cfg}
}

// Collect gathers all requested context
func (c *Collector) Collect() (*Context, error) {
	ctx := &Context{
		Files: make(map[string]string),
		Env:   make(map[string]string),
	}

	// Collect git context
	if c.config.Git.Enabled {
		gitCtx, err := c.collectGit()
		if err != nil {
			// Git context is optional, log but don't fail
			fmt.Fprintf(os.Stderr, "Warning: failed to collect git context: %v\n", err)
		} else {
			ctx.Git = *gitCtx
		}
	}

	// Collect file context
	files, err := c.collectFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to collect file context: %w", err)
	}
	ctx.Files = files

	// Collect environment
	ctx.Env = c.collectEnv()

	return ctx, nil
}

func (c *Collector) collectGit() (*GitContext, error) {
	// Check if we're in a git repo
	if _, err := exec.LookPath("git"); err != nil {
		return nil, fmt.Errorf("git not found in PATH")
	}

	// Check if this is a git repo
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
		return &GitContext{IsRepo: false}, nil
	}

	ctx := &GitContext{IsRepo: true}

	// Get current branch
	if out, err := exec.Command("git", "branch", "--show-current").Output(); err == nil {
		ctx.Branch = strings.TrimSpace(string(out))
	}

	// Get current commit
	if out, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output(); err == nil {
		ctx.Commit = strings.TrimSpace(string(out))
	}

	// Get diff
	diffArgs := []string{"diff"}
	if len(c.config.Git.Include) > 0 {
		diffArgs = append(diffArgs, "--")
		diffArgs = append(diffArgs, c.config.Git.Include...)
	}
	
	if out, err := exec.Command("git", diffArgs...).Output(); err == nil {
		ctx.Diff = c.filterDiff(string(out))
	}

	// Get status
	if out, err := exec.Command("git", "status", "--porcelain").Output(); err == nil {
		ctx.Status = string(out)
	}

	// Get recent history
	if c.config.Git.IncludeHistory > 0 {
		format := "%h|%s|%an|%ar"
		if out, err := exec.Command("git", "log", fmt.Sprintf("-%d", c.config.Git.IncludeHistory), fmt.Sprintf("--format=%s", format)).Output(); err == nil {
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			for _, line := range lines {
				parts := strings.SplitN(line, "|", 4)
				if len(parts) == 4 {
					ctx.History = append(ctx.History, Commit{
						Hash:    parts[0],
						Message: parts[1],
						Author:  parts[2],
						Date:    parts[3],
					})
				}
			}
		}
	}

	return ctx, nil
}

func (c *Collector) filterDiff(diff string) string {
	lines := strings.Split(diff, "\n")
	if len(lines) > c.config.Git.MaxDiffLines && c.config.Git.MaxDiffLines > 0 {
		return strings.Join(lines[:c.config.Git.MaxDiffLines], "\n") + "\n... [diff truncated]"
	}
	return diff
}

func (c *Collector) collectFiles() (map[string]string, error) {
	files := make(map[string]string)

	for _, pattern := range c.config.Files.Include {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue // Invalid pattern, skip
		}

		for _, path := range matches {
			// Check if excluded
			if c.isExcluded(path) {
				continue
			}

			// Handle directories
			info, err := os.Stat(path)
			if err != nil {
				continue
			}

			if info.IsDir() {
				dirFiles, err := c.collectDir(path)
				if err != nil {
					continue
				}
				for k, v := range dirFiles {
					files[k] = v
				}
			} else {
				content, err := c.readFile(path)
				if err != nil {
					continue
				}
				files[path] = content
			}
		}
	}

	return files, nil
}

func (c *Collector) collectDir(dir string) (map[string]string, error) {
	files := make(map[string]string)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		
		if c.isExcluded(path) {
			continue
		}

		if entry.IsDir() {
			subFiles, err := c.collectDir(path)
			if err != nil {
				continue
			}
			for k, v := range subFiles {
				files[k] = v
			}
		} else {
			content, err := c.readFile(path)
			if err != nil {
				continue
			}
			files[path] = content
		}
	}

	return files, nil
}

func (c *Collector) readFile(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}

	if c.config.Files.MaxSize > 0 && info.Size() > c.config.Files.MaxSize {
		return fmt.Sprintf("[File too large: %d bytes]", info.Size()), nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func (c *Collector) isExcluded(path string) bool {
	for _, pattern := range c.config.Files.Exclude {
		matched, err := filepath.Match(pattern, filepath.Base(path))
		if err == nil && matched {
			return true
		}
		
		// Also check if path contains the pattern
		if strings.Contains(path, pattern) {
			return true
		}
	}
	return false
}

func (c *Collector) collectEnv() map[string]string {
	env := make(map[string]string)

	for _, key := range c.config.Env.Expose {
		if value := os.Getenv(key); value != "" {
			env[key] = value
		}
	}

	return env
}

// ParseSize parses a size string like "100kb" or "1mb"
func ParseSize(s string) (int64, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	
	multipliers := map[string]int64{
		"b":  1,
		"kb": 1024,
		"mb": 1024 * 1024,
		"gb": 1024 * 1024 * 1024,
	}

	for suffix, multiplier := range multipliers {
		if strings.HasSuffix(s, suffix) {
			n, err := strconv.ParseInt(strings.TrimSuffix(s, suffix), 10, 64)
			if err != nil {
				return 0, err
			}
			return n * multiplier, nil
		}
	}

	// No suffix, assume bytes
	return strconv.ParseInt(s, 10, 64)
}
