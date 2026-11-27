# file-tree

A colorful terminal file tree viewer with filtering, depth control, and size display.

## Usage

```bash
go run main.go
go run main.go /home/user --depth 3
go run main.go . --ignore node_modules --ignore .git
go run main.go . --dirs-only --depth 2
go run main.go . --size --hidden
```

## Features

- Color-coded directories and symlinks
- Depth limiting
- Ignore patterns (supports globs)
- Show/hide hidden files
- Directories-only mode
- File size display
- File/directory counts summary

## Made in [discord.gg/codeshare](https://discord.gg/codeshare) · [astra-dev.com.tr](https://astra-dev.com.tr)

## License

MIT
