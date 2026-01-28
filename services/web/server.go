package web

import (
	"fmt"
	"html/template" // Added import
	"net/http"

	"github.com/mxpv/podsync/pkg/model"
	log "github.com/sirupsen/logrus"
)

type Server struct {
	http.Server
	storage Storage // Added storage field
}

// Updated Storage interface
type Storage interface {
	WalkFeeds(func(*model.Feed) error) error
}

type Config struct {
	// Hostname to use for download links
	Hostname string `toml:"hostname"`
	// Port is a server port to listen to
	Port int `toml:"port"`
	// Bind a specific IP addresses for server
	// "*": bind all IP addresses which is default option
	// localhost or 127.0.0.1  bind a single IPv4 address
	BindAddress string `toml:"bind_address"`
	// Flag indicating if the server will use TLS
	TLS bool `toml:"tls"`
	// Path to a certificate file for TLS connections
	CertificatePath string `toml:"certificate_path"`
	// Path to a private key file for TLS connections
	KeyFilePath string `toml:"key_file_path"`
	// Specify path for reverse proxy and only [A-Za-z0-9]
	Path string `toml:"path"`
	// DataDir is a path to a directory to keep XML feeds and downloaded episodes,
	// that will be available to user via web server for download.
	DataDir string `toml:"data_dir"`
}

// Changed storage type to the Storage interface
func New(cfg Config, fs http.FileSystem, appStorage Storage) *Server {
	port := cfg.Port
	if port == 0 {
		port = 8080
	}

	bindAddress := cfg.BindAddress
	if bindAddress == "*" {
		bindAddress = ""
	}

	srv := Server{
		storage: appStorage, // Initialize the storage field
	}

	srv.Addr = fmt.Sprintf("%s:%d", bindAddress, port)
	log.Debugf("using address: %s:%s", bindAddress, srv.Addr)

	fileServer := http.FileServer(fs) // Use fs for the file server

	log.Debugf("handle path: /%s", cfg.Path)
	http.Handle(fmt.Sprintf("/%s", cfg.Path), fileServer)

	// Register the status handler
	http.HandleFunc("/status", srv.statusHandler)
	log.Debugf("handle path: /status")

	return &srv
}

// statusHandler iterates over feeds and reports the count.
func (s *Server) statusHandler(w http.ResponseWriter, r *http.Request) {
	log.Infof("Status page accessed by %s", r.RemoteAddr)

	var feeds []*model.Feed
	err := s.storage.WalkFeeds(func(feed *model.Feed) error {
		feeds = append(feeds, feed)
		return nil
	})

	if err != nil {
		log.Errorf("Error walking feeds: %v", err)
		http.Error(w, "Failed to retrieve feed status", http.StatusInternalServerError)
		return
	}

	numFeeds := len(feeds)
	log.Infof("Found %d feeds to display on status page", numFeeds)

	// Define the path to the template
	// For now, relative to the execution directory.
	// Consider making this configurable or using embed.
	templatePath := "services/web/templates/status.html"

	// Parse the template
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		log.Errorf("Error parsing status template: %v", err)
		http.Error(w, "Internal Server Error: Could not parse template", http.StatusInternalServerError)
		return
	}

	// Prepare data for the template
	data := struct {
		Feeds []*model.Feed
	}{
		Feeds: feeds,
	}

	// Execute the template
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = tmpl.Execute(w, data)
	if err != nil {
		log.Errorf("Error executing status template: %v", err)
		// Avoid writing to w if headers already sent, though Execute usually handles this.
		// If http.Error is called after partial write, it might be problematic.
		// For simplicity, we'll call it. A more robust solution might be needed.
		http.Error(w, "Internal Server Error: Could not execute template", http.StatusInternalServerError)
		return
	}
}
