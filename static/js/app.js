// Initialize Mermaid
mermaid.initialize({
    startOnLoad: false,
    theme: 'default',
    securityLevel: 'loose'
});

// State management
let lastValidSVG = '';
let currentSource = '';
let isSourceVisible = false;

// Status indicator
const statusDiv = document.getElementById('status');
function setStatus(connected) {
    if (connected) {
        statusDiv.textContent = '● Connected - Watching for changes';
        statusDiv.className = 'status connected';
    } else {
        statusDiv.textContent = '● Disconnected - Reconnecting...';
        statusDiv.className = 'status disconnected';
    }
}

// Toggle source panel
function toggleSource() {
    isSourceVisible = !isSourceVisible;
    const panel = document.getElementById('sourcePanel');
    const btn = event.target;

    if (isSourceVisible) {
        panel.className = 'visible';
        btn.textContent = 'Hide Source';
    } else {
        panel.className = '';
        btn.textContent = 'Show Source';
    }
}

// Update diagram with error preservation
function updateDiagram(diagramSource) {
    currentSource = diagramSource;
    document.getElementById('sourceCode').textContent = diagramSource;

    const outputDiv = document.getElementById('mermaidOutput');
    const errorDiv = document.getElementById('error');
    errorDiv.textContent = '';
    errorDiv.className = '';

    try {
        mermaid.render('graphDiv', diagramSource)
            .then(result => {
                outputDiv.innerHTML = result.svg;
                lastValidSVG = result.svg;
            })
            .catch(error => {
                errorDiv.textContent = 'Error rendering diagram: ' + error.message;
                errorDiv.className = 'visible';
                console.error('Error rendering diagram:', error);
                // Keep lastValidSVG displayed in outputDiv
            });
    } catch (error) {
        errorDiv.textContent = 'Error parsing diagram: ' + error.message;
        errorDiv.className = 'visible';
        console.error('Error parsing diagram:', error);
        // Keep lastValidSVG displayed in outputDiv
    }
}

// SSE connection
const eventsource = new EventSource('/events');

eventsource.onopen = function() {
    console.log('SSE connection opened');
    setStatus(true);
};

eventsource.onmessage = function(event) {
    console.log('Received update');
    updateDiagram(event.data);
};

eventsource.onerror = function(error) {
    console.error('SSE error:', error);
    setStatus(false);
    // EventSource automatically attempts to reconnect
};

// Initial render with data from HTML element
document.addEventListener('DOMContentLoaded', function() {
    const appElement = document.getElementById('app');
    const initialDiagram = appElement.dataset.initialDiagram;

    if (initialDiagram && initialDiagram.trim()) {
        updateDiagram(initialDiagram);
    }
});
