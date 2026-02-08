# Mermaid Diagram Viewer - Live Reload

A live-reloading Mermaid diagram viewer powered by Go and Server-Sent Events (SSE). Edit your diagram files in any text editor and see the changes instantly in your browser without manual refresh.

## Features

- **Live Reload**: Automatically updates the diagram when you save changes to your `.mermaid` file
- **Error Preservation**: If a diagram fails to render, the previous valid diagram remains visible with an error message
- **Source Toggle**: View the raw Mermaid source code with a toggle button
- **Multi-Client Support**: Multiple browser windows/tabs stay synchronized
- **No Refresh Required**: Updates stream instantly via Server-Sent Events

## Installation

### Prerequisites

- Go 1.21+ installed
- A web browser

### Build from Source

```bash
git clone <repository-url>
cd mermaid-viewer
go build -o mermaid-viewer
```

## Usage

### Start the Viewer

```bash
./mermaid-viewer path/to/your-diagram.mermaid
```

Or run directly with Go:

```bash
go run main.go path/to/your-diagram.mermaid
```

### View in Browser

Open your browser to: **http://localhost:8080**

### Edit and Watch

1. Open your `.mermaid` file in your favorite text editor
2. Make changes and save
3. Watch the diagram update automatically in the browser

## Example

Create a test diagram:

```bash
cat > example.mermaid << 'EOF'
graph TD
    A[Start] --> B{Is it working?}
    B -->|Yes| C[Great!]
    B -->|No| D[Try Again]
    D --> A
EOF
```

Run the viewer:

```bash
./mermaid-viewer example.mermaid
```

Open http://localhost:8080 in your browser and start editing `example.mermaid`!

## Architecture

### Backend (Go)

- **SSE Broker** (`internal/sse/broker.go`): Manages connections via Server-Sent Events
- **File Watcher** (`internal/watcher/watcher.go`): Uses `fsnotify` to detect file changes with 100ms debouncing
- **HTML Handler** (`internal/handlers/html.go`): Serves the viewer page with initial diagram content
- **Main** (`main.go`): CLI entry point and HTTP server setup

### Frontend (Browser)

- **HTML** (`templates/viewer.html`): Clean template with data attributes for initialization
- **CSS** (`static/css/style.css`): Separated stylesheet for all visual styling
- **JavaScript** (`static/js/app.js`): Frontend logic including:
  - **Mermaid.js Integration**: Renders diagrams from text syntax
  - **EventSource API**: Receives live updates from the server
  - **Error Handling**: Preserves last valid SVG when rendering fails
  - **Source Panel**: Toggleable view of raw Mermaid code

## Development

### Run Tests

```bash
go test ./...
```

### Project Structure

```
mermaid-viewer/
├── main.go                      # Entry point
├── internal/
│   ├── sse/
│   │   └── broker.go           # SSE connection manager
│   ├── watcher/
│   │   └── watcher.go          # File watching with debouncing
│   └── handlers/
│       └── html.go             # HTML template handler
├── templates/
│   └── viewer.html             # HTML template
├── static/
│   ├── css/
│   │   └── style.css           # Stylesheet
│   └── js/
│       └── app.js              # Frontend JavaScript (SSE client + Mermaid.js)
├── _docs/
│   └── original.html           # Original static viewer (reference)
├── go.mod
├── go.sum
└── README.md
```

## How It Works

1. **Startup**: Server reads the specified `.mermaid` file and serves the viewer HTML
2. **Initial Render**: Browser loads the page and renders the initial diagram
3. **File Watch**: Go server watches the file for changes using `fsnotify`
4. **Change Detection**: When you save the file, the watcher detects it (debounced by 100ms)
5. **Broadcast**: Server broadcasts the new content to all connected browsers via SSE
6. **Live Update**: Browser receives the update and re-renders the diagram

## Error Handling

- **Invalid Syntax**: Error message displayed, previous diagram preserved
- **File Read Errors**: Logged on server, error event sent to clients
- **Connection Loss**: Browser automatically reconnects via EventSource
- **Multiple Rapid Saves**: Debounced to prevent excessive re-renders

## Troubleshooting

### Port Already in Use

If port 8080 is already taken, modify `main.go` to use a different port:

```go
http.ListenAndServe(":8081", nil)  // Change to desired port
```

### File Not Found

Ensure the path to your `.mermaid` file is correct. The server accepts both absolute and relative paths.

### Diagram Not Updating

- Check the server logs for errors
- Verify the file is being saved properly
- Try refreshing the browser page
- Ensure your text editor isn't using atomic saves that change the inode

## Original Static Viewer

The original single-file HTML viewer has been preserved in `_docs/original.html` for reference.

## License

MIT License - feel free to use, modify and distribute as needed.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Learn More

For more information about Mermaid diagram syntax, visit the [official Mermaid documentation](https://mermaid.js.org/intro/).

## Credits

Built with:
- [Mermaid.js](https://mermaid.js.org/) - Diagram rendering
- [fsnotify](https://github.com/fsnotify/fsnotify) - File system notifications
- [Go](https://golang.org/) - Backend server
