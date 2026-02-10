# Sonar: Semantic & Spatial Scraping Framework

> **Status:** Active Development
> **Language:** Go (Golang)
> **Dependencies:** Minimal (`golang.org/x/net/html` only)

Sonar is a Go framework designed to solve the **"Fragile Selector Problem"** in web scraping. Instead of relying on brittle CSS selectors (like `div.css-1xy3 > span`) that break whenever a website updates its layout, Sonar uses **Semantic Anchors** (human-readable text) and **Spatial Traversal** (relative positioning) to locate data.

If a human can find "Total Price" and look to the right to see "$500", Sonar can too—regardless of the underlying DOM structure.

---

## 🚀 Core Philosophy

The framework operates on a simple 3-step mental model:

1.  **Ping (Anchor):** Find a stable, visible element by its text (e.g., "Username:", "Order Total").
2.  **Echo (Traversal):** Navigate relative to that anchor (e.g., "The box below this", "The input next to this").
3.  **Capture:** Extract the data you reached.

---

## 📦 Installation

Initialize your project and get the package:

```bash
go get sonar
```

*Note: As this is a local project, ensure it's in your `go.mod` path or vendored correctly.*

---

## 📖 Quick Start

Here is a complete example of extracting a price next to a label:

```go
package main

import (
	"fmt"
	"time"
	"sonar"
)

func main() {
	// 1. Initialize Sonar with the Static driver (native Go, fast)
	s := sonar.New(sonar.Config{
		Driver:  sonar.Static, // Uses net/http + x/net/html
		Timeout: 30 * time.Second,
	})

	// 2. Navigate to a URL
	page, err := s.Navigate("https://example.com/invoice/123")
	if err != nil {
		panic(err)
	}

	// 3. Find "Total:" and get the element immediately to its right
	// HTML: <div><span>Total:</span> <strong>$99.00</strong></div>
	price := page.Ping("Total:").Right(1).Text()
	
	fmt.Println("Extracted Price:", price)
}
```

---

## 📚 API Reference

### 1. Initialization & Configuration

Sonar supports multiple drivers. Currently, the `Static` driver is fully implemented for fast, JavaScript-free scraping.

```go
cfg := sonar.Config{
    Driver:  sonar.Static, // Uses net/http + x/net/html
    Timeout: 10 * time.Second,
}
s := sonar.New(cfg)
```

### 2. Locators ("Ping")

These methods are your entry points into the DOM. They search the entire page for an anchor.

| Method | Description | Example |
| :--- | :--- | :--- |
| `Ping(text)` | Finds the first node with **exact** text content. Handles text nodes intelligently by returning the parent element. | `page.Ping("Invoice #")` |
| `PingFuzzy(pattern)` | Finds a node matching a **Regex** pattern. Useful for dynamic text like "Order #1234". | `page.PingFuzzy("^Order #\\d+")` |
| `PingIcon(label)` | Finds images or icons by `aria-label`, `alt`, or `title`. | `page.PingIcon("Settings")` |

### 3. Spatial Traversal ("Echo")

Once you have an anchor, move around the DOM relative to it.

| Method | Mental Model | DOM Behavior |
| :--- | :--- | :--- |
| `Right(n)` | "The element to the right" | Traverses `NextSibling` `n` times. |
| `Below(n)` | "The element visually below" | Traverses `NextSibling` `n` times (Logic approximates block flow). |
| `Inside()` | "Look inside this container" | enters the **First Child** of the current node. |
| `Container(tag)` | "The box this belongs to" | Traverses up `Parent` until it finds `tag` (e.g., `tr`, `div`). |
| `NextInput()` | "The form field for this label" | Intelligent search for the closest `<input>`, `<textarea>`, or `<select>` following the node. |

### 4. Extraction ("Capture")

Methods to get data out of the node you matched.

| Method | Description |
| :--- | :--- |
| `Text()` | Returns the trimmed text content of the node and its children. |
| `Attr(name)` | Returns the value of an attribute (e.g., `href`, `src`, `class`). |

### 5. Interaction (Static Driver Supported)

Even with the Static driver, Sonar can simulate interactions by manipulating the in-memory DOM and performing subsequent requests.

| Method | Description | Behavior (Static Driver) |
| :--- | :--- | :--- |
| `Type(text)` | Simulates typing into an input. | Updates the `value` attribute of the in-memory `<input>` node. |
| `Click()` | Simulates a click. | **Links (`<a>`):** Navigates to the `href`.<br>**Submit Buttons:** Finds the parent form, collects all input values, and performs a POST submission. |

---

## 🧩 Common Patterns & Recipes

### Scenario A: Tables (Scoped Search)

**Goal:** Find the "Status" of "Server-01" in a table where rows change order.

```go
// 1. Find the specific server name (Anchor)
// 2. Scope to its row (Container)
// 3. Find the status cell in that row (Inside -> Ping/Traversal)

status := page.
    Ping("Server-01").      // Find the row identifier
    Container("tr").        // Jump up to the Row <tr>
    Ping("Status").         // Re-search ONLY inside that row (if header exists) OR:
    // ... more commonly for tables:
    Container("tr").Ping("Running") // If looking for specific status
```

*Better Table Strategy using purely spatial:*

```go
// Assuming columns: [Name] [IP] [Status]
status := page.Ping("Server-01").Right(2).Text() 
// "Server-01" -> Right(1)=IP -> Right(2)=Status
```

### Scenario B: Forms

**Goal:** Fill out a login form reliably without using IDs.

```go
// 1. Find inputs relative to their labels
userField := page.Ping("Username").NextInput()
passField := page.Ping("Password").NextInput()

// 2. Fill them out (updates in-memory DOM)
userField.Type("admin")
passField.Type("secret123")

// 3. Submit the form
dashboardPage, err := page.Ping("Login").Click()
if err != nil {
    log.Fatal(err)
}
fmt.Println("Logged in:", dashboardPage.URL)
```

### Scenario C: Lists / Key-Value Pairs

**Goal:** Extract data from a definition list or key-value layout.

```html
<div class="info">
  <span>Date:</span> <span>2023-10-27</span>
</div>
```

```go
date := page.Ping("Date:").Right(1).Text()
```

---

## 🛠 Driver Architecture

### Static Driver (Default)
-   **Backed by:** `net/http` and `golang.org/x/net/html`.
-   **Pros:** Extremely fast, low memory, no external dependencies (Chrome/Headless).
-   **Cons:** Cannot execute JavaScript. Cannot handle Single Page Apps (SPAs) that render client-side.
-   **Best for:** Server-side rendered pages, blogs, wikis, simple dashboards.

### Dynamic Driver (Planned)
-   **Backed by:** `chromedp` or similar.
-   **Pros:** Full JavaScript execution, screenshots, clicking, typing.
-   **Cons:** Slower, requires browser binary.
-   **Status:** Interface defined, but implementation is currently a placeholder to keep the core lightweight.

---

## 🤝 Contributing

1.  Fork the project.
2.  Create your feature branch (`git checkout -b feature/AmazingFeature`).
3.  Commit your changes (`git commit -m 'Add some AmazingFeature'`).
4.  Push to the branch (`git push origin feature/AmazingFeature`).
5.  Open a Pull Request.

---

## 📄 License

Distributed under the MIT License. See `LICENSE` for more information.
