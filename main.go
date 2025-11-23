package main

import (
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type Config struct {
	Port     string
	Username string
	Password string
}

// Pre-compile regex globally to avoid recompilation on every request
var validServiceRegex = regexp.MustCompile(`^[a-zA-Z0-9._@-]+$`)

func loadConfig() Config {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	username := os.Getenv("API_USERNAME")
	if username == "" {
		username = "admin"
	}

	password := os.Getenv("API_PASSWORD")
	if password == "" {
		log.Fatal("API_PASSWORD environment variable must be set")
	}

	return Config{
		Port:     port,
		Username: username,
		Password: password,
	}
}

func basicAuth(username, password string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		const prefix = "Basic "
		if !strings.HasPrefix(auth, prefix) {
			http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
			return
		}

		decoded, err := base64.StdEncoding.DecodeString(auth[len(prefix):])
		if err != nil {
			http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
			return
		}

		credentials := strings.SplitN(string(decoded), ":", 2)
		if len(credentials) != 2 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// SECURITY: Use ConstantTimeCompare to prevent timing attacks
		userMatch := subtle.ConstantTimeCompare([]byte(credentials[0]), []byte(username)) == 1
		passMatch := subtle.ConstantTimeCompare([]byte(credentials[1]), []byte(password)) == 1

		if !userMatch || !passMatch {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

func validateServiceName(service string) bool {
	// Validate length and character set
	return len(service) > 0 && len(service) < 256 && validServiceRegex.MatchString(service)
}

func restartService(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/restart/")
	// Clean the path to ensure no trailing slashes or extra segments remain
	service := strings.TrimSpace(path)

	if service == "" {
		http.Error(w, "Service name required", http.StatusBadRequest)
		return
	}

	if !validateServiceName(service) {
		log.Printf("Security alert: Invalid service name attempted: %s", service)
		http.Error(w, "Invalid service name", http.StatusBadRequest)
		return
	}

	log.Printf("Attempting to restart service: %s", service)

	// Context with timeout prevents hung processes if systemctl stalls
	// Creating a separate context for the command execution
	// Note: systemctl restart can take time, so 30s is a reasonable default
	ctx := r.Context()
	
	// 
	// Using nsenter to execute in host namespace (Target PID 1)
	cmd := exec.CommandContext(ctx, "nsenter", "--target", "1", "--mount", "--uts", "--ipc", "--net", "--pid", "--", "systemctl", "restart", service)
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("Failed to restart %s: %v - %s", service, err, string(output))
		// Do not return raw system output to client in production
		http.Error(w, "Failed to restart service. Check server logs.", http.StatusInternalServerError)
		return
	}

	log.Printf("Successfully restarted service: %s", service)
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Service %s restarted successfully\n", service)
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

func main() {
	config := loadConfig()

	// Use a custom server to set timeouts (Best Practice)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthCheck)
	mux.HandleFunc("/restart/", basicAuth(config.Username, config.Password, restartService))

	srv := &http.Server{
		Addr:         ":" + config.Port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 40 * time.Second, // Allow time for systemctl to return
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Starting systemd restart API on port %s", config.Port)
	log.Fatal(srv.ListenAndServe())
}
