# Sonar: Semantic & Spatial Scraping Framework

> **Project:** Sonar
> **Language:** Go (Golang)
> **Ecosystem:** Complementary to `Agron` (Security) and `Blueprint` (Scaffolding).

## 1. Core Philosophy
**Sonar** solves the "Fragile Selector Problem". Instead of relying on brittle CSS selectors (e.g., `div.css-1xy3 > span`), Sonar uses **Semantic Anchors** (human-readable text) and **Spatial Traversal** (relative position).

### The Metaphor
1.  **Ping (Anchor):** Find a stable text element (e.g., "Total Price:").
2.  **Echo (Traversal):** Move relative to that anchor (Below, Right, Inside).
3.  **Capture:** Extract the data.

---

## 2. Architecture
* **Driver Interface:** Agnostic backend. Can use `static` (net/html) for speed or `dynamic` (chromedp) for JS-heavy sites.
* **Node:** A unified element wrapper that exposes spatial navigation methods.

---

## 3. API Specification

### 3.1 Initialization

    s := sonar.New(sonar.Config{ Driver: sonar.Dynamic, Timeout: 30 * time.Second })
    page, _ := s.Navigate("https://target.com")

### 3.2 Locator Methods ("Ping")
The entry point to find an Anchor.

| Method | Signature | Description |
| :--- | :--- | :--- |
| `Ping` | `Ping(text string)` | Finds first visible node with exact text (trimmed). |
| `PingFuzzy` | `PingFuzzy(pattern string)` | Uses Regex/Levenshtein for approximate matching. |
| `PingIcon` | `PingIcon(label string)` | Finds by `aria-label`, `alt`, or `title`. |

### 3.3 Spatial Methods ("Echo")
Navigation relative to the Anchor.

| Method | Mental Model (Logic) | DOM Behavior |
| :--- | :--- | :--- |
| `Below(n)` | "The element visually under this one" | Next Sibling or Child of Next Sibling. |
| `Right(n)` | "The element to the right" | Next Sibling (inline). |
| `Inside()` | "Look inside this box" | First Child traversal. |
| `Container(tag)`| "The box this element belongs to" | `Closest(tag)` (Parent traversal). |
| `NextInput()` | "The form field for this label" | Finds closest `<input>`/`<textarea>` after node. |

### 3.4 Extraction Methods ("Capture")
| Method | Description |
| :--- | :--- |
| `Text()` | Returns inner text (trimmed). |
| `Attr(name)` | Returns attribute value (e.g., "href"). |
| `Download(path)`| Saves resource to disk. |
| `Type(str)` | Enters text (Dynamic driver only). |
| `Click()` | Simulates click (Dynamic driver only). |

---

## 4. Code Generation Examples (AI Mental Model)

### Scenario A: Static Price Extraction
**Goal:** Get value next to "Price:" label.

    // HTML: <div><span>Price:</span> <b>$500</b></div>
    price, err := page.Ping("Price:").Right(1).Text()

### Scenario B: Dynamic Table Row
**Goal:** Get "Status" of "Server-01" (where IDs change).

    // Strategy: Find row by server name -> Scope to Row -> Find Status col
    status, err := page.
        Ping("Server-01").      // Anchor
        Container("tr").        // Scope
        Ping("Status").         // Re-orient (optional)
        Below(1).               // Move to value
        Text()

### Scenario C: Robust Login (Interaction)
**Goal:** Login without using CSS IDs.

    page.Ping("Username").NextInput().Type("admin")
    page.Ping("Password").NextInput().Type("secret123")
    page.Ping("Log In").Click()

---

## 5. Ecosystem Integration

### 5.1 With `Agron` (Security)
Sonar pipes data to Agron for immediate encryption, ensuring sensitive scraped data never touches disk in plaintext.

    raw, _ := page.Ping("API Key:").Right(1).Text()
    // Encrypt immediately using Agron's iron-clad security
    encrypted := agron.Seal(raw, agron.LoadKey())

### 5.2 With `Blueprint` (Scaffolding)
Blueprint generates Sonar boilerplates.
* **CLI:** `blueprint generate scraper --name="amazon_tracker" --type="sonar"`
* **Output:** Creates `scrapers/amazon.go` with `Sonar` struct and `Ping/Echo` logic pre-filled.

---

## 6. Guidelines for AI Agents
1.  **Prefer Text:** Always try `Ping("Label")` before falling back to CSS classes.
2.  **Think Relative:** If the user describes position ("next to", "under"), use `Right()` or `Below()`.
3.  **Scope:** Use `Container()` to isolate sections (like table rows or product cards) before extracting details.
