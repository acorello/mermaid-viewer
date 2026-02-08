# Quick Start Guide

Get up and running with the Mermaid Live Viewer in 60 seconds!

## 1. Build the Application

```bash
go build -o mermaid-viewer
```

## 2. Create a Diagram File

```bash
cat > my-diagram.mermaid << 'EOF'
graph TD
    A[Start] --> B{Is it working?}
    B -->|Yes| C[Great!]
    B -->|No| D[Try Again]
    D --> A
EOF
```

## 3. Start the Viewer

```bash
./mermaid-viewer my-diagram.mermaid
```

You should see:
```
2026/02/08 16:13:34 Watching file: /Users/you/my-diagram.mermaid
2026/02/08 16:13:34 SSE broker started
2026/02/08 16:13:34 Watching: /Users/you/my-diagram.mermaid
2026/02/08 16:13:34 Server running at: http://localhost:8080
2026/02/08 16:13:34 Press Ctrl+C to stop
```

## 4. Open Your Browser

Navigate to: **http://localhost:8080**

## 5. Edit and Watch!

Open `my-diagram.mermaid` in your favorite editor and make changes:

```mermaid
graph TD
    A[Start] --> B{Is it working?}
    B -->|Yes| C[Excellent! 🎉]
    B -->|No| D[Debug]
    D --> E[Fix Issues]
    E --> A
    C --> F[Ship It!]
```

Save the file and watch your browser update automatically!

## Features to Try

### View Source Code
Click the "Show Source" button to see the raw Mermaid syntax.

### Test Error Handling
Add invalid syntax and save:
```
graph TD
    A[Invalid --> Syntax
```

Notice how:
- The error message appears at the top
- Your previous valid diagram remains visible
- When you fix the syntax, the diagram updates

### Multiple Windows
Open http://localhost:8080 in multiple browser tabs or windows. They all stay synchronized when you save changes!

## Common Diagram Types

### Flowchart
```mermaid
graph TD
    A[Christmas] -->|Get money| B(Go shopping)
    B --> C{Let me think}
    C -->|One| D[Laptop]
    C -->|Two| E[iPhone]
    C -->|Three| F[Car]
```

### Sequence Diagram
```mermaid
sequenceDiagram
    Alice->>Bob: Hello Bob, how are you?
    Bob-->>Alice: Great!
    Alice-)Bob: See you later!
```

### Class Diagram
```mermaid
classDiagram
    Animal <|-- Duck
    Animal <|-- Fish
    Animal : +int age
    Animal : +String gender
    Animal: +isMammal()
    class Duck{
        +String beakColor
        +swim()
        +quack()
    }
```

### Gantt Chart
```mermaid
gantt
    title A Gantt Diagram
    dateFormat  YYYY-MM-DD
    section Section
    A task           :a1, 2014-01-01, 30d
    Another task     :after a1, 20d
```

## Tips

1. **Save Often**: The viewer updates on every save with 100ms debouncing
2. **Syntax Help**: Visit https://mermaid.js.org/intro/ for complete syntax reference
3. **Port in Use?**: Edit `main.go` and change `:8080` to another port
4. **Multiple Files?**: Run multiple instances on different ports

## Troubleshooting

**Diagram not updating?**
- Check the terminal for error messages
- Ensure the file is being saved properly
- Try refreshing the browser

**Port already in use?**
```bash
lsof -ti:8080 | xargs kill  # Kill process on port 8080
```

**File not found?**
Use absolute or relative paths:
```bash
./mermaid-viewer ./diagrams/my-diagram.mermaid
./mermaid-viewer /full/path/to/diagram.mermaid
```

## Next Steps

- Read the full [README.md](README.md) for architecture details
- Check [CLAUDE.md](CLAUDE.md) for development guidelines
- Explore example diagrams at https://mermaid.js.org/intro/

Happy diagramming! 📊✨
