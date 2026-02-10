package sonar

import (
	"fmt"
	"net/url"
	"regexp"
)

// Ping finds the first node with the exact text content.
func (n *Node) Ping(text string) *Node {
	found := n.findNode(func(curr *Node) bool {
		return curr.Text() == text
	})
	if found != nil && found.impl.Tag() == "" {
		parent := found.impl.Parent()
		if parent != nil {
			return &Node{impl: parent, page: n.page}
		}
	}
	return found
}

// PingFuzzy finds the first node matching the regex pattern.
func (n *Node) PingFuzzy(pattern string) *Node {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	found := n.findNode(func(curr *Node) bool {
		return re.MatchString(curr.Text())
	})
	if found != nil && found.impl.Tag() == "" {
		parent := found.impl.Parent()
		if parent != nil {
			return &Node{impl: parent, page: n.page}
		}
	}
	return found
}

// PingIcon finds an icon/image by aria-label, alt, or title.
func (n *Node) PingIcon(label string) *Node {
	return n.findNode(func(curr *Node) bool {
		return curr.Attr("aria-label") == label ||
			curr.Attr("alt") == label ||
			curr.Attr("title") == label
	})
}

// Below moves to the next sibling or traversing down the DOM tree visually.
func (n *Node) Below(count int) *Node {
	curr := n
	for i := 0; i < count; i++ {
		next := curr.impl.NextSibling()
		if next != nil {
			curr = &Node{impl: next, page: n.page}
			continue
		}
		return nil
	}
	return curr
}

// Right moves to the right. In DOM, often the next sibling.
func (n *Node) Right(count int) *Node {
	curr := n
	for i := 0; i < count; i++ {
		next := curr.impl.NextSibling()
		if next == nil {
			return nil
		}
		curr = &Node{impl: next, page: n.page}
	}
	return curr
}

// Inside looks inside the current node (first child).
func (n *Node) Inside() *Node {
	children := n.impl.Children()
	if len(children) > 0 {
		return &Node{impl: children[0], page: n.page}
	}
	return nil
}

// Container finds the closest ancestor with the given tag.
func (n *Node) Container(tag string) *Node {
	curr := n.impl.Parent()
	for curr != nil {
		if curr.Tag() == tag {
			return &Node{impl: curr, page: n.page}
		}
		curr = curr.Parent()
	}
	return nil
}

// NextInput finds the closest input/textarea following this node.
func (n *Node) NextInput() *Node {
	curr := n.impl.NextSibling()
	for curr != nil {
		tag := curr.Tag()
		if tag == "input" || tag == "textarea" || tag == "select" {
			return &Node{impl: curr, page: n.page}
		}
		if found := findFirstInput(curr); found != nil {
			return &Node{impl: found, page: n.page}
		}
		curr = curr.NextSibling()
	}
	return nil
}

func findFirstInput(n NodeImplementation) NodeImplementation {
	if tag := n.Tag(); tag == "input" || tag == "textarea" || tag == "select" {
		return n
	}
	for _, c := range n.Children() {
		if res := findFirstInput(c); res != nil {
			return res
		}
	}
	return nil
}

func (n *Node) Text() string {
	if n == nil || n.impl == nil {
		return ""
	}
	return n.impl.Text()
}

func (n *Node) Attr(name string) string {
	if n == nil || n.impl == nil {
		return ""
	}
	return n.impl.Attr(name)
}

// Type simulates typing into an input field by setting its value attribute.
func (n *Node) Type(text string) error {
	tag := n.impl.Tag()
	if tag != "input" && tag != "textarea" {
		return fmt.Errorf("Type() can only be called on input or textarea, got %s", tag)
	}
	n.impl.SetAttr("value", text)
	return nil
}

// Click simulates clicking a node.
func (n *Node) Click() (*Page, error) {
	if n.page == nil {
		return nil, fmt.Errorf("detached node")
	}
	if n.page.Driver == nil {
		return nil, fmt.Errorf("no driver")
	}

	tag := n.impl.Tag()
	
	// Handle Anchor Links
	if tag == "a" {
		href := n.Attr("href")
		if href == "" {
			return nil, fmt.Errorf("anchor has no href")
		}
		dest, err := resolveURL(n.page.URL, href)
		if err != nil {
			return nil, err
		}
		return n.page.Driver.Navigate(dest)
	}
	
	// Handle Submit Buttons (button or input[type=submit])
	if tag == "button" || (tag == "input" && n.Attr("type") == "submit") {
		// Find parent form
		formNode := n.Container("form")
		if formNode == nil {
			return nil, fmt.Errorf("submit button outside form")
		}
		
		// Extract action
		action := formNode.Attr("action")
		// Default action is current URL
		if action == "" {
			action = n.page.URL
		} else {
			var err error
			action, err = resolveURL(n.page.URL, action)
			if err != nil {
				return nil, err
			}
		}
		
		// Collect inputs
		values := make(map[string]string)
		collectInputs(formNode, values)
		
		// If the clicked button has a name/value, include it (it was clicked)
		if name := n.Attr("name"); name != "" {
			values[name] = n.Attr("value")
		}
		
		return n.page.Driver.Submit(action, values)
	}

	return nil, fmt.Errorf("Click() not supported for <%s>", tag)
}

func resolveURL(baseStr, refStr string) (string, error) {
	baseURL, err := url.Parse(baseStr)
	if err != nil {
		return "", err
	}
	refURL, err := url.Parse(refStr)
	if err != nil {
		return "", err
	}
	return baseURL.ResolveReference(refURL).String(), nil
}

func collectInputs(form *Node, values map[string]string) {
	var finder func(*Node)
	finder = func(curr *Node) {
		tag := curr.impl.Tag()
		if tag == "input" || tag == "textarea" || tag == "select" {
			name := curr.Attr("name")
			if name != "" {
				// Only set if not already set (first match wins or explicit override)
				if _, exists := values[name]; !exists {
					values[name] = curr.Attr("value")
				}
			}
		}
		for _, c := range curr.impl.Children() {
			finder(&Node{impl: c, page: form.page})
		}
	}
	finder(form)
}

func (n *Node) Download(path string) error {
	return fmt.Errorf("not implemented")
}

func (n *Node) findNode(predicate func(*Node) bool) *Node {
	for _, c := range n.impl.Children() {
		child := &Node{impl: c, page: n.page}
		if found := child.findNode(predicate); found != nil {
			return found
		}
	}
	if predicate(n) {
		return n
	}
	return nil
}
