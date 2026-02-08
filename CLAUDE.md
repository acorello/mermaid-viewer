# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Goal

Build a live-reloading Mermaid diagram viewer with a Go HTTP server backend that watches a diagram file and streams updates to the browser in real-time.

### Target Architecture

1. **Go HTTP Server**:
   - Accepts file path as CLI argument pointing to a `.mermaid` diagram file
   - Watches the file for changes using filesystem notifications
   - Serves an HTML page with embedded Mermaid.js viewer
   - Streams diagram updates to browser via Server-Sent Events (SSE)

2. **HTML Frontend**:
   - Embedded Mermaid.js viewer (loaded from CDN)
   - JavaScript SSE client listening for diagram updates
   - Automatic re-rendering when new diagram received
   - Toggleable panel to view diagram source code
   - Error handling: display error message without clearing previous valid diagram

3. **User Experience**:
   - User edits `.mermaid` file in their text editor
   - Server detects change and streams updated content via SSE
   - Browser receives update and re-renders diagram live
   - If new diagram fails to render, show error but keep previous diagram visible

### Features NOT Needed

- No load/save file controls (server handles file watching)
- No editable textbox for diagram (edit in external editor)
- Single-file HTML constraint removed (now a proper Go web application)

## Current State

The `index.html` file is the **starting point/reference implementation**. It's a self-contained static Mermaid viewer with:

- **Rendering Logic** (lines 172-195): `renderDiagram()` function shows the pattern for:
  - Taking Mermaid text input
  - Calling `mermaid.render()` to generate SVG
  - Error handling with try/catch and promise rejection
  - Displaying errors without clearing output

- **Mermaid Initialization** (lines 160-164): Configuration to use:
  ```javascript
  mermaid.initialize({
      startOnLoad: false,
      theme: 'default',
      securityLevel: 'loose'
  });
  ```

- **UI Structure**: Reference for layout (input section, output section, examples) - adapt the output section and add toggleable source panel

- **File I/O** (lines 204-239): Load/save functions - not needed in final version but show File API usage

## Development Tasks

### Go Backend Components Needed

1. **File Watcher**: Use `fsnotify` or similar to watch the diagram file
2. **SSE Handler**: Endpoint that maintains connections and streams updates
3. **Static Handler**: Serve the HTML page with embedded viewer
4. **CLI Argument Parsing**: Accept file path as argument

### Frontend Components Needed

1. **SSE Client**: JavaScript `EventSource` to receive diagram updates
2. **Update Handler**: Function to receive new diagram text and call `mermaid.render()`
3. **Error Handling**: Show error message while preserving previous valid SVG
4. **Source Toggle**: Panel/button to show/hide the raw Mermaid source code
5. **Remove**: File input, save button, textarea editing, clear button

## Go Development Commands

When Go code is added:
- **Run**: `go run main.go <path-to-diagram.mermaid>`
- **Build**: `go build -o mermaid-viewer`
- **Test**: `go test ./...`
- **Dependencies**: `go mod init` and `go mod tidy` for dependency management

## Key Implementation Notes

- **SSE Format**: Server should send events as `data: <mermaid-diagram-text>\n\n`
- **Error Resilience**: Store last successfully rendered SVG in JavaScript; on render failure, keep it visible and show error
- **Source Panel**: Use CSS toggle (display: none/block) to show/hide `<pre>` element with diagram source
- **Debouncing**: Consider debouncing file watch events to avoid rapid re-renders during file saves
