package sonar

import (
	"fmt"
	"time"
)

// DriverType defines the type of driver to use.
type DriverType string

const (
	Static  DriverType = "static"
	Dynamic DriverType = "dynamic"
)

// Config holds the configuration for the Sonar instance.
type Config struct {
	Driver  DriverType
	Timeout time.Duration
}

// Sonar is the main entry point for the framework.
type Sonar struct {
	config Config
	driver Driver
}

// New creates a new Sonar instance.
func New(cfg Config) *Sonar {
	var drv Driver
	if cfg.Driver == Static {
		drv = newStaticDriver(cfg.Timeout)
	} else {
		if cfg.Driver == "" {
			drv = newStaticDriver(cfg.Timeout)
		} else {
			drv = &noopDriver{}
		}
	}
	
	return &Sonar{
		config: cfg,
		driver: drv,
	}
}

// Navigate goes to the specified URL.
func (s *Sonar) Navigate(url string) (*Page, error) {
	if s.driver == nil {
		return nil, fmt.Errorf("driver not initialized")
	}
	return s.driver.Navigate(url)
}

// Driver interface defines the methods a backend must implement.
type Driver interface {
	Navigate(url string) (*Page, error)
	Submit(url string, values map[string]string) (*Page, error)
}

// Page represents a loaded web page.
type Page struct {
	Root   *Node
	URL    string
	Driver Driver
}

// Ping finds the first visible node with exact text (trimmed).
func (p *Page) Ping(text string) *Node {
	if p.Root == nil {
		return nil
	}
	return p.Root.Ping(text)
}

// Node represents a DOM element with spatial capabilities.
type Node struct {
	impl NodeImplementation
	page *Page
}

// NodeImplementation is the interface for the underlying node (HTML node or Chrome node).
type NodeImplementation interface {
	Text() string
	Attr(name string) string
	SetAttr(name, value string)
	Parent() NodeImplementation
	Children() []NodeImplementation
	NextSibling() NodeImplementation
	PrevSibling() NodeImplementation
	Tag() string
}

type noopDriver struct{}

func (d *noopDriver) Navigate(url string) (*Page, error) {
	return nil, fmt.Errorf("dynamic driver not implemented (requires external dependencies)")
}

func (d *noopDriver) Submit(url string, values map[string]string) (*Page, error) {
	return nil, fmt.Errorf("dynamic driver not implemented")
}
