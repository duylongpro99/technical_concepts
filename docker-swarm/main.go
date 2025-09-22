package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// ServiceInfo represents basic service information
type ServiceInfo struct {
	ServiceName string    `json:"service_name"`
	NodeID      string    `json:"node_id"`
	Hostname    string    `json:"hostname"`
	Timestamp   time.Time `json:"timestamp"`
	Version     string    `json:"version"`
}

func main() {
	// Get service information from environment variables
	serviceName := getEnv("SERVICE_NAME", "demo-service")
	nodeID := getEnv("NODE_ID", "unknown")
	version := getEnv("SERVICE_VERSION", "1.0.0")
	port := getEnv("PORT", "8080")

	// Get hostname
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	// Create service info
	serviceInfo := ServiceInfo{
		ServiceName: serviceName,
		NodeID:      nodeID,
		Hostname:    hostname,
		Version:     version,
	}

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Service info endpoint
	http.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		serviceInfo.Timestamp = time.Now()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(serviceInfo)
	})

	// Root endpoint
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		serviceInfo.Timestamp = time.Now()
		response := fmt.Sprintf(`
Docker Swarm Demo Service
========================
Service: %s
Node: %s  
Hostname: %s
Version: %s
Time: %s

This service demonstrates Docker Swarm load balancing.
Each request may be handled by a different container instance.
`, serviceInfo.ServiceName, serviceInfo.NodeID, serviceInfo.Hostname, 
		   serviceInfo.Version, serviceInfo.Timestamp.Format(time.RFC3339))
		
		w.Write([]byte(response))
	})

	fmt.Printf("Starting %s on port %s\n", serviceName, port)
	fmt.Printf("Node: %s, Hostname: %s\n", nodeID, hostname)
	
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}