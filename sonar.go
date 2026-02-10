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
		// Placeholder for dynamic driver or default to static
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
}

// Page represents a loaded web page.
type Page struct {
	Root *Node
}

// Ping finds the first visible node with exact text (trimmed).
// This is the entry point for finding anchors on the page.
func (p *Page) Ping(text string) *Node {
	if p.Root == nil {
		return nil
	}
	return p.Root.Ping(text)
}

// Node represents a DOM element with spatial capabilities.
type Node struct {
	impl NodeImplementation
}

// NodeImplementation is the interface for the underlying node (HTML node or Chrome node).
type NodeImplementation interface {
	Text() string
	Attr(name string) string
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
