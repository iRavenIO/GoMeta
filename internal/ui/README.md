# internal/ui - Terminal UI Components

## Overview

The `ui` package provides terminal user interface components including progress bars, spinners, tables, and interactive prompts for the GoMeta CLI.

## Features

- **Progress Bars**: Visual progress indicators
- **Spinners**: Loading animations
- **Tables**: Formatted table output
- **Interactive Prompts**: User input with validation
- **Color Support**: Terminal color output
- **Unicode Support**: Box drawing and symbols

## Usage

```go
import "github.com/kousha/gometa/internal/ui"

// Progress bar
pb := ui.NewProgressBar(100)
for i := 0; i < 100; i++ {
    pb.Increment()
    time.Sleep(10 * time.Millisecond)
}

// Spinner
spinner := ui.NewSpinner("Processing...")
spinner.Start()
// ... long operation ...
spinner.Stop()

// Table
table := ui.NewTable()
table.AddRow("Module", "Status", "Duration")
table.AddRow("parser", "✓", "1.2s")
table.Render()

// Interactive prompt
name := ui.Prompt("Enter project name:")
```

## Components

- **ProgressBar**: Visual progress tracking
- **Spinner**: Loading indicator with customizable frames
- **Table**: Formatted table with columns and borders
- **Prompt**: Interactive user input
- **Color**: Terminal color support

## See Also

- [../output/](../output/) - Output formatting
- [../../cmd/](../../cmd/) - CLI using UI components
