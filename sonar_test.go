package sonar

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestStaticDriver(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Minified HTML to avoid whitespace issues in strict traversal
		html := `<html><body><div id="container"><span>Label:</span><b>Value</b></div><table><tr><td>Row1</td><td>Data1</td></tr><tr><td>Row2</td><td>Data2</td></tr></table><form><label>Username</label><input type="text" name="user"></form></body></html>`
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintln(w, html)
	}))
	defer ts.Close()

	s := New(Config{Driver: Static, Timeout: 10 * time.Second})
	page, err := s.Navigate(ts.URL)
	if err != nil {
		t.Fatalf("Navigate failed: %v", err)
	}

	label := page.Ping("Label:")
	if label == nil {
		t.Fatal("Ping('Label:') not found")
	}
	if txt := label.Text(); txt != "Label:" {
		t.Errorf("Expected 'Label:', got %q", txt)
	}

	right1 := label.Right(1)
	if right1 == nil {
		t.Fatal("Right(1) is nil")
	}
	if txt := right1.Text(); txt != "Value" {
		t.Errorf("Expected 'Value', got %q", txt)
	}

	container := label.Container("div")
	if container == nil {
		t.Error("Container('div') not found")
	}

	username := page.Ping("Username")
	if username == nil {
		t.Fatal("Ping('Username') not found")
	}
	inp := username.NextInput()
	if inp == nil {
		t.Error("NextInput() not found")
	}
}
