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
	
	if err := inp.Type("testuser"); err != nil {
		t.Errorf("Type failed: %v", err)
	}
	if val := inp.Attr("value"); val != "testuser" {
		t.Errorf("Expected value 'testuser', got %q", val)
	}
}

func TestClick(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/page1", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `<html><body><a href="/page2">Go to Page 2</a></body></html>`)
	})
	mux.HandleFunc("/page2", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `<html><body><h1>Welcome to Page 2</h1></body></html>`)
	})
	
	ts := httptest.NewServer(mux)
	defer ts.Close()

	s := New(Config{Driver: Static, Timeout: 10 * time.Second})
	page, err := s.Navigate(ts.URL + "/page1")
	if err != nil {
		t.Fatalf("Navigate failed: %v", err)
	}
	
	link := page.Ping("Go to Page 2")
	if link == nil {
		t.Fatal("Link not found")
	}
	
	page2, err := link.Click()
	if err != nil {
		t.Fatalf("Click failed: %v", err)
	}
	
	h1 := page2.Ping("Welcome to Page 2")
	if h1 == nil {
		t.Error("Navigation failed, could not find header on page 2")
	}
}

func TestFormSubmit(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `
		<html><body>
		<form action="/dashboard" method="POST">
			<label>Name: <input type="text" name="username" value=""></label>
			<label>Pass: <input type="password" name="password" value=""></label>
			<button type="submit">Login</button>
		</form>
		</body></html>
		`)
	})
	mux.HandleFunc("/dashboard", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		r.ParseForm()
		user := r.FormValue("username")
		// pass := r.FormValue("password")
		
		fmt.Fprintf(w, `<html><body><h1>Welcome %s</h1></body></html>`, user)
	})
	
	ts := httptest.NewServer(mux)
	defer ts.Close()

	s := New(Config{Driver: Static, Timeout: 10 * time.Second})
	page, err := s.Navigate(ts.URL + "/login")
	if err != nil {
		t.Fatalf("Navigate failed: %v", err)
	}
	
	// Helper to set inputs
	setInputValue(page.Root, "username", "admin")
	setInputValue(page.Root, "password", "secret")
	
	loginBtn := page.Ping("Login")
	if loginBtn == nil {
		t.Fatal("Login button not found")
	}
	
	dashboard, err := loginBtn.Click()
	if err != nil {
		t.Fatalf("Click failed: %v", err)
	}
	
	welcome := dashboard.Ping("Welcome admin")
	if welcome == nil {
		t.Error("Dashboard not loaded or username missing")
	}
}

// Recursive helper to find and set input value
func setInputValue(root *Node, name, value string) {
	var finder func(*Node)
	finder = func(curr *Node) {
		tag := curr.impl.Tag()
		if tag == "input" && curr.Attr("name") == name {
			curr.Type(value)
			// Don't return, might be duplicates (though usually unique names)
		}
		for _, c := range curr.impl.Children() {
			child := &Node{impl: c, page: root.page}
			finder(child)
		}
	}
	finder(root)
}
