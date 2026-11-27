// File Tree - Display directory structure as a visual tree
// Made in discord.gg/codeshare · astra-dev.com.tr
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Config struct {
	MaxDepth    int
	ShowHidden  bool
	DirsOnly    bool
	IgnoreList  []string
	NoColor     bool
	ShowSize    bool
	ShowCount   bool
}

type Stats struct {
	Dirs  int
	Files int
}

var (
	colorDir   = "\x1b[34m"
	colorLink  = "\x1b[36m"
	colorReset = "\x1b[0m"
	colorDim   = "\x1b[90m"
	colorSize  = "\x1b[33m"
)

func shouldIgnore(name string, ignoreList []string) bool {
	for _, pat := range ignoreList {
		matched, _ := filepath.Match(pat, name)
		if matched {
			return true
		}
		if name == pat {
			return true
		}
	}
	return false
}

func formatSize(size int64) string {
	switch {
	case size >= 1<<30:
		return fmt.Sprintf("%.1fG", float64(size)/(1<<30))
	case size >= 1<<20:
		return fmt.Sprintf("%.1fM", float64(size)/(1<<20))
	case size >= 1<<10:
		return fmt.Sprintf("%.1fK", float64(size)/(1<<10))
	default:
		return fmt.Sprintf("%dB", size)
	}
}

func walkTree(path string, prefix string, depth int, cfg *Config, stats *Stats) {
	if cfg.MaxDepth > 0 && depth > cfg.MaxDepth {
		return
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s [error: %v]\n", prefix, err)
		return
	}

	// Filter entries
	var filtered []os.DirEntry
	for _, e := range entries {
		name := e.Name()
		if !cfg.ShowHidden && strings.HasPrefix(name, ".") {
			continue
		}
		if shouldIgnore(name, cfg.IgnoreList) {
			continue
		}
		if cfg.DirsOnly && !e.IsDir() {
			continue
		}
		filtered = append(filtered, e)
	}

	// Sort: dirs first, then files, alphabetically
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].IsDir() != filtered[j].IsDir() {
			return filtered[i].IsDir()
		}
		return strings.ToLower(filtered[i].Name()) < strings.ToLower(filtered[j].Name())
	})

	for i, entry := range filtered {
		isLast := i == len(filtered)-1
		connector := "├── "
		childPrefix := prefix + "│   "
		if isLast {
			connector = "└── "
			childPrefix = prefix + "    "
		}

		name := entry.Name()
		info, _ := entry.Info()

		var label string
		if entry.IsDir() {
			stats.Dirs++
			if cfg.NoColor {
				label = name + "/"
			} else {
				label = colorDir + name + "/" + colorReset
			}
		} else if entry.Type()&os.ModeSymlink != 0 {
			target, _ := os.Readlink(filepath.Join(path, name))
			if cfg.NoColor {
				label = name + " -> " + target
			} else {
				label = colorLink + name + colorReset + " -> " + target
			}
			stats.Files++
		} else {
			stats.Files++
			label = name
		}

		sizeStr := ""
		if cfg.ShowSize && info != nil && !entry.IsDir() {
			if cfg.NoColor {
				sizeStr = fmt.Sprintf(" [%s]", formatSize(info.Size()))
			} else {
				sizeStr = colorSize + fmt.Sprintf(" [%s]", formatSize(info.Size())) + colorReset
			}
		}

		fmt.Printf("%s%s%s%s\n", prefix, connector, label, sizeStr)

		if entry.IsDir() {
			walkTree(filepath.Join(path, name), childPrefix, depth+1, cfg, stats)
		}
	}
}

func usage() {
	fmt.Println(`File Tree
Usage:
  file-tree [path] [options]

Options:
  --depth N        Max depth (default: unlimited)
  --hidden         Show hidden files/dirs
  --dirs-only      Show only directories
  --ignore PATTERN Ignore pattern (can repeat)
  --no-color       Disable colors
  --size           Show file sizes
  --help           Show this help

Examples:
  file-tree
  file-tree /home/user --depth 3
  file-tree . --ignore node_modules --ignore .git
  file-tree . --dirs-only --depth 2
  file-tree . --size --hidden`)
}

func main() {
	args := os.Args[1:]

	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		usage()
		return
	}

	cfg := &Config{
		MaxDepth:   0,
		IgnoreList: []string{},
		
	}

	root := "."

	i := 0
	for i < len(args) {
		switch args[i] {
		case "--depth":
			if i+1 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &cfg.MaxDepth)
				i++
			}
		case "--hidden":
			cfg.ShowHidden = true
		case "--dirs-only":
			cfg.DirsOnly = true
		case "--ignore":
			if i+1 < len(args) {
				cfg.IgnoreList = append(cfg.IgnoreList, args[i+1])
				i++
			}
		case "--no-color":
			cfg.NoColor = true
		case "--size":
			cfg.ShowSize = true
		default:
			if !strings.HasPrefix(args[i], "--") {
				root = args[i]
			}
		}
		i++
	}

	// Check root exists
	info, err := os.Stat(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: '%s' is not a directory\n", root)
		os.Exit(1)
	}

	absRoot, _ := filepath.Abs(root)
	if cfg.NoColor {
		fmt.Println(absRoot)
	} else {
		fmt.Println(colorDir + absRoot + colorReset)
	}

	stats := &Stats{}
	walkTree(root, "", 1, cfg, stats)

	if cfg.NoColor {
		fmt.Printf("\n%d directories, %d files\n", stats.Dirs, stats.Files)
	} else {
		fmt.Printf("\n%s%d directories%s, %d files\n", colorDim, stats.Dirs, colorReset, stats.Files)
	}
}
