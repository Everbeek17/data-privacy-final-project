package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
)

func isLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func localOnly(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopback(r) {
			http.NotFound(w, r)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// NewHandler never logs request bodies, addresses, or gameplay details.
func NewHandler(cfg Config, store *Store, webDir, configPath string) http.Handler {
	mux := http.NewServeMux()
	static := http.FileServer(http.Dir(webDir))
	mux.Handle("/", static)
	mux.Handle("/dashboard.html", localOnly(static))
	mux.Handle("/dashboard.js", localOnly(static))
	mux.HandleFunc("/config.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, configPath)
	})

	mux.HandleFunc("/api/report", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var rep Report
		dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&rep); err != nil {
			http.Error(w, "invalid report", http.StatusBadRequest)
			return
		}
		if err := cfg.ValidateReport(rep); err != nil {
			http.Error(w, "invalid report: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := store.Append(rep); err != nil {
			http.Error(w, "could not save report", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.Handle("/api/summary", localOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, sums, err := store.Totals()
		if err != nil {
			http.Error(w, "could not read reports", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Estimate(cfg, n, sums))
	})))
	return noCache(mux)
}

func noCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dataDir := flag.String("data", "data", "directory for reports.csv")
	configPath := flag.String("config", "config.json", "public game configuration")
	webDir := flag.String("web", "web", "static files directory")
	flag.Parse()

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	store, err := NewStore(*dataDir, cfg)
	if err != nil {
		log.Fatal(err)
	}

	_, port, _ := net.SplitHostPort(*addr)
	fmt.Printf("Dashboard (this laptop only): http://localhost:%s/dashboard.html\n", port)
	fmt.Println("Game URLs for the iPad (plain HTTP, trusted local network only):")
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil && !ipn.IP.IsLoopback() && !strings.HasPrefix(ipn.IP.String(), "169.254.") {
				fmt.Printf("  http://%s:%s/\n", ipn.IP, port)
			}
		}
	}
	log.Fatal(http.ListenAndServe(*addr, NewHandler(cfg, store, *webDir, *configPath)))
}
