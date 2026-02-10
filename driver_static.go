package sonar

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type staticDriver struct {
	client *http.Client
}

func newStaticDriver(timeout time.Duration) *staticDriver {
	return &staticDriver{
		client: &http.Client{Timeout: timeout},
	}
}

func (d *staticDriver) Navigate(url string) (*Page, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Sonar/1.0")

	resp, err := d.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, err
	}

	return &Page{
		Root: &Node{impl: &staticNode{n: doc}},
	}, nil
}

type staticNode struct {
	n *html.Node
}

func (s *staticNode) Text() string {
	if s.n.Type == html.TextNode {
		return strings.TrimSpace(s.n.Data)
	}
	var sb strings.Builder
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.TextNode {
			sb.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(s.n)
	return strings.TrimSpace(sb.String())
}

func (s *staticNode) Attr(name string) string {
	for _, a := range s.n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func (s *staticNode) Parent() NodeImplementation {
	if s.n.Parent == nil {
		return nil
	}
	return &staticNode{n: s.n.Parent}
}

func (s *staticNode) Children() []NodeImplementation {
	var children []NodeImplementation
	for c := s.n.FirstChild; c != nil; c = c.NextSibling {
		children = append(children, &staticNode{n: c})
	}
	return children
}

func (s *staticNode) NextSibling() NodeImplementation {
	if s.n.NextSibling == nil {
		return nil
	}
	return &staticNode{n: s.n.NextSibling}
}

func (s *staticNode) PrevSibling() NodeImplementation {
	if s.n.PrevSibling == nil {
		return nil
	}
	return &staticNode{n: s.n.PrevSibling}
}

func (s *staticNode) Tag() string {
	if s.n.Type == html.ElementNode {
		return s.n.Data
	}
	return ""
}
