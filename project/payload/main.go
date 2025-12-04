package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "log"
    "net/http"
    "sync"
    "time"
)

type PayloadService struct {
    ID        string
    Port      int
    StartTime time.Time
    mu        sync.RWMutex
    Healthy   bool
}

func (ps *PayloadService) healthHandler(w http.ResponseWriter, r *http.Request) {
    ps.mu.RLock()
    defer ps.mu.RUnlock()
    
    status := "healthy"
    if !ps.Healthy {
        status = "unhealthy"
    }
    
    response := map[string]interface{}{
        "id":         ps.ID,
        "status":     status,
        "started_at": ps.StartTime.Format(time.RFC3339),
        "uptime":     time.Since(ps.StartTime).String(),
        "port":       ps.Port,
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (ps *PayloadService) toggleHealth(w http.ResponseWriter, r *http.Request) {
    ps.mu.Lock()
    ps.Healthy = !ps.Healthy
    ps.mu.Unlock()
    
    response := map[string]interface{}{
        "message": fmt.Sprintf("Health toggled. Now healthy: %v", ps.Healthy),
        "healthy": ps.Healthy,
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (ps *PayloadService) stop(w http.ResponseWriter, r *http.Request) {
    log.Printf("Service %s received stop command", ps.ID)
    
    response := map[string]interface{}{
        "message": fmt.Sprintf("Service %s stopping", ps.ID),
        "id":      ps.ID,
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
    
    // В реальной системе здесь был бы graceful shutdown
    // Для демо просто выходим
    go func() {
        time.Sleep(100 * time.Millisecond)
        log.Fatalf("Service %s stopped by command", ps.ID)
    }()
}

func main() {
    port := flag.Int("port", 8080, "Port to listen on")
    id := flag.String("id", "payload-1", "Service instance ID")
    flag.Parse()
    
    service := &PayloadService{
        ID:        *id,
        Port:      *port,
        StartTime: time.Now(),
        Healthy:   true,
    }
    
    http.HandleFunc("/health", service.healthHandler)
    http.HandleFunc("/toggle", service.toggleHealth)
    http.HandleFunc("/stop", service.stop)
    
    addr := fmt.Sprintf(":%d", *port)
    log.Printf("🚀 Payload service %s starting on port %d", *id, *port)
    log.Printf("📡 Endpoints:")
    log.Printf("  GET :%d/health - Health check", *port)
    log.Printf("  GET :%d/toggle - Toggle health status", *port)
    log.Printf("  GET :%d/stop - Stop service", *port)
    
    if err := http.ListenAndServe(addr, nil); err != nil {
        log.Fatal(err)
    }
}