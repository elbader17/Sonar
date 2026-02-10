# Sonar

Semantic & Spatial Scraping Framework in Go.

## Overview

Sonar solves the "Fragile Selector Problem" by using **Semantic Anchors** (text) and **Spatial Traversal** (relative position) instead of brittle CSS selectors.

## Philosophy

1.  **Ping (Anchor):** Find a stable text element (e.g., "Total Price:").
2.  **Echo (Traversal):** Move relative to that anchor (Below, Right, Inside).
3.  **Capture:** Extract the data.

## Installation

```bash
go get github.com/yourusername/sonar
```

## Usage

```go
package main

import (
	"fmt"
	"time"
	"sonar"
)

func main() {
	// Initialize Sonar with Static driver (net/http + net/html)
	s := sonar.New(sonar.Config{
		Driver:  sonar.Static,
		Timeout: 30 * time.Second,
	})

	// Navigate
	page, err := s.Navigate("https://example.com")
	if err != nil {
		panic(err)
	}

	// Scenario: Extract Price next to label
	// HTML: <div><span>Price:</span> <b>$500</b></div>
	priceNode := page.Ping("Price:").Right(1)
	if priceNode != nil {
		fmt.Println("Price:", priceNode.Text())
	}
}
```

## Features

-   **Drivers**: Static (fast, native) and Dynamic (extensible interface).
-   **Locators**: `Ping` (text), `PingFuzzy` (regex), `PingIcon` (attributes).
-   **Traversal**: `Below`, `Right`, `Inside`, `Container`, `NextInput`.
-   **Extraction**: `Text`, `Attr`.

## License

MIT
