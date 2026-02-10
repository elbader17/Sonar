package sonar

import (
	"fmt"
	"regexp"
)

// Ping finds the first node with the exact text content.
func (n *Node) Ping(text string) *Node {
	found := n.findNode(func(curr *Node) bool {
		return curr.Text() == text
	})
	if found != nil && found.impl.Tag() == "" {
		// If we matched a text node, return its parent element
		parent := found.impl.Parent()
		if parent != nil {
			return &Node{impl: parent}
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
			return &Node{impl: parent}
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
// In a semantic scraping context, "Below" usually means the next element in the DOM flow.
// We'll approximate this by looking at next siblings.
func (n *Node) Below(count int) *Node {
	curr := n
	for i := 0; i < count; i++ {
		next := curr.impl.NextSibling()
		if next != nil {
			curr = &Node{impl: next}
			continue
		}
		// If no next sibling, we stop.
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
		curr = &Node{impl: next}
	}
	return curr
}

// Inside looks inside the current node (first child).
func (n *Node) Inside() *Node {
	children := n.impl.Children()
	if len(children) > 0 {
		return &Node{impl: children[0]}
	}
	return nil
}

// Container finds the closest ancestor with the given tag.
func (n *Node) Container(tag string) *Node {
	curr := n.impl.Parent()
	for curr != nil {
		if curr.Tag() == tag {
			return &Node{impl: curr}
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
			return &Node{impl: curr}
		}
		if found := findFirstInput(curr); found != nil {
			return &Node{impl: found}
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

func (n *Node) Type(text string) error {
	return fmt.Errorf("Type() not supported in static driver")
}

func (n *Node) Click() error {
	return fmt.Errorf("Click() not supported in static driver")
}

func (n *Node) Download(path string) error {
	return fmt.Errorf("not implemented")
}

func (n *Node) findNode(predicate func(*Node) bool) *Node {
	// Post-order traversal: check descendants first
	for _, c := range n.impl.Children() {
		child := &Node{impl: c}
		if found := child.findNode(predicate); found != nil {
			return found
		}
	}
	// Check self
	if predicate(n) {
		return n
	}
	return nil
}
