package sonar

import (
	"fmt"
	"net/http"
	"net/url"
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

func (d *staticDriver) Navigate(targetURL string) (*Page, error) {
	req, err := http.NewRequest("GET", targetURL, nil)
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
	
	page := &Page{
		URL:    targetURL,
		Driver: d,
	}
	rootNode := &Node{
		impl: &staticNode{n: doc},
		page: page,
	}
	page.Root = rootNode
	return page, nil
}

func (d *staticDriver) Submit(targetURL string, values map[string]string) (*Page, error) {
	formValues := url.Values{}
	for k, v := range values {
		formValues.Set(k, v)
	}
	
	// PostForm sends POST
	resp, err := d.client.PostForm(targetURL, formValues)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		// Just warn, don't fail, because redirects (3xx) are handled by client automatically
		// but 4xx/5xx should error?
		// PostForm follows redirects? Yes usually.
		return nil, fmt.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, err
	}
	
	page := &Page{
		URL:    targetURL,
		Driver: d,
	}
	rootNode := &Node{
		impl: &staticNode{n: doc},
		page: page,
	}
	page.Root = rootNode
	return page, nil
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

func (s *staticNode) SetAttr(name, value string) {
	for i, a := range s.n.Attr {
		if a.Key == name {
			s.n.Attr[i].Val = value
			return
		}
	}
	s.n.Attr = append(s.n.Attr, html.Attribute{Key: name, Val: value})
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
