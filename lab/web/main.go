// web-trap: a fake WordPress site that logs everything bots and attackers do.
//
// It never runs or stores anything an attacker sends: requests are only
// recorded (as JSON lines) and answered with canned fake pages.
package main

import (
	"bytes"
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	serverHeader = "Apache/2.4.62 (Debian)"
	maxBodyBytes = 64 << 10 // read at most 64 KB of any request body
	maxField     = 1024     // truncate any single logged value to this length
	maxHeaders   = 50       // log at most this many headers per request
)

// event is one line of web.json. Field names follow Cowrie's style
// (eventid, src_ip, username, password) so both logs are easy to analyse.
type event struct {
	Timestamp string            `json:"timestamp"`
	EventID   string            `json:"eventid"`
	SrcIP     string            `json:"src_ip"`
	SrcPort   string            `json:"src_port"`
	Method    string            `json:"method"`
	Path      string            `json:"path"`
	Query     string            `json:"query,omitempty"`
	Host      string            `json:"host,omitempty"`
	UserAgent string            `json:"user_agent,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Body      string            `json:"body,omitempty"`
	Username  string            `json:"username,omitempty"`
	Password  string            `json:"password,omitempty"`
	Status    int               `json:"status"`
}

// eventLog writes events as JSON lines; safe for concurrent requests.
type eventLog struct {
	mu  sync.Mutex
	enc *json.Encoder
}

func (l *eventLog) write(e event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.enc.Encode(e); err != nil {
		log.Printf("writing event: %v", err)
	}
}

func clip(s string) string {
	if len(s) > maxField {
		return s[:maxField] + "...[truncated]"
	}
	return s
}

type honeypot struct {
	log *eventLog
}

func (h *honeypot) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Server", serverHeader)

	// Read the body once (size-limited), keep a copy for the log, and put it
	// back so form parsing still works.
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		r.Body = io.NopCloser(bytes.NewReader(body))
	}

	ev := newEvent(r, "web.request")
	ev.Body = clip(string(body))

	path := r.URL.Path
	switch {
	case path == "/" || path == "/index.php":
		ev.Status = http.StatusOK
		render(w, homeTmpl, nil, ev.Status)

	case path == "/wp-login.php":
		h.login(w, r, &ev)

	case path == "/wp-admin" || strings.HasPrefix(path, "/wp-admin/"):
		// Like real WordPress: logged-out visitors are sent to the login page.
		ev.Status = http.StatusFound
		q := url.Values{"redirect_to": {path}, "reauth": {"1"}}
		http.Redirect(w, r, "/wp-login.php?"+q.Encode(), ev.Status)

	case path == "/xmlrpc.php":
		h.xmlrpc(w, r, &ev)

	case path == "/.env":
		// Bait: bots scan for leaked .env files. Every value here is fake.
		ev.EventID = "web.bait.env"
		ev.Status = http.StatusOK
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(ev.Status)
		io.WriteString(w, fakeEnv)

	default:
		ev.Status = http.StatusNotFound
		render(w, notFoundTmpl, map[string]string{"Path": path, "Host": clip(r.Host)}, ev.Status)
	}

	h.log.write(ev)
}

// login serves the fake WordPress login form. Every attempt fails.
func (h *honeypot) login(w http.ResponseWriter, r *http.Request, ev *event) {
	ev.Status = http.StatusOK
	data := map[string]string{}

	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		user := r.PostForm.Get("log") // WordPress's own field names
		pass := r.PostForm.Get("pwd")

		ev.EventID = "web.login.attempt"
		ev.Username = clip(user)
		ev.Password = clip(pass)
		ev.Body = "" // the credentials are already in their own fields

		data["User"] = user
		if user == "" {
			data["Error"] = "empty"
		} else {
			data["Error"] = "wrong"
		}
	}
	render(w, loginTmpl, data, ev.Status)
}

// xmlrpc imitates WordPress's XML-RPC endpoint, a favourite target for
// password-guessing bots. Every login it receives "fails".
func (h *honeypot) xmlrpc(w http.ResponseWriter, r *http.Request, ev *event) {
	ev.Status = http.StatusOK
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(ev.Status)
		io.WriteString(w, "XML-RPC server accepts POST requests only.")
		return
	}
	ev.EventID = "web.xmlrpc"
	w.Header().Set("Content-Type", "text/xml; charset=UTF-8")
	w.WriteHeader(ev.Status)
	io.WriteString(w, xmlrpcFault)
}

func newEvent(r *http.Request, id string) event {
	ip, port, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	headers := make(map[string]string, len(r.Header))
	for k, v := range r.Header {
		if len(headers) >= maxHeaders {
			break
		}
		headers[k] = clip(strings.Join(v, ", "))
	}
	return event{
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		EventID:   id,
		SrcIP:     ip,
		SrcPort:   port,
		Method:    clip(r.Method),
		Path:      clip(r.URL.Path),
		Query:     clip(r.URL.RawQuery),
		Host:      clip(r.Host),
		UserAgent: clip(r.UserAgent()),
		Headers:   headers,
	}
}

func render(w http.ResponseWriter, t *template.Template, data any, status int) {
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.WriteHeader(status)
	if err := t.Execute(w, data); err != nil {
		log.Printf("rendering %s: %v", t.Name(), err)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	logPath := getenv("LOG_PATH", "/data/web.json")
	addr := getenv("LISTEN_ADDR", ":8080")

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		log.Fatalf("opening log file: %v", err)
	}
	defer f.Close()

	// Every event goes to the log file and to stdout (docker compose logs).
	h := &honeypot{log: &eventLog{enc: json.NewEncoder(io.MultiWriter(f, os.Stdout))}}

	srv := &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          log.New(io.Discard, "", 0), // don't spam on scanner garbage
	}
	log.Printf("web-trap listening on %s, logging to %s", addr, logPath)
	log.Fatal(srv.ListenAndServe())
}
