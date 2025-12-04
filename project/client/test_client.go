package main

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"
)

// Локальные структуры для клиента
type ServiceConfig struct {
    Name    string   `json:"name"`
    Command string   `json:"command"`
    Args    []string `json:"args"`
    Port    int      `json:"port"`
}

type ScaleRequest struct {
    ServiceName string `json:"service_name"`
    Replicas    int    `json:"replicas"`
}

type ClusterStatus struct {
    TotalInstances  int `json:"total_instances"`
    Healthy         int `json:"healthy"`
    Unhealthy       int `json:"unhealthy"`
    DesiredReplicas int `json:"desired_replicas"`
}

func printStatus(controllerURL string) {
    resp, err := http.Get(controllerURL + "/status")
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }
    defer resp.Body.Close()
    
    body, _ := io.ReadAll(resp.Body)
    var status ClusterStatus
    json.Unmarshal(body, &status)
    
    fmt.Println("=== Cluster Status ===")
    fmt.Printf("Total instances: %d (Healthy: %d, Unhealthy: %d)\n", 
        status.TotalInstances, status.Healthy, status.Unhealthy)
    fmt.Printf("Desired replicas: %d\n", status.DesiredReplicas)
    fmt.Println()
}

func main() {
    controllerURL := "http://localhost:8000"
    
    fmt.Println("1. Checking initial status...")
    printStatus(controllerURL)
    
    time.Sleep(2 * time.Second)
    
    fmt.Println("2. Adding payload service config...")
    config := ServiceConfig{
        Name:    "payload",
        Command: "./payload",
        Args:    []string{"-port", "8080"},
        Port:    8080,
    }
    
    jsonData, _ := json.Marshal(config)
    resp, _ := http.Post(controllerURL+"/config", "application/json", 
        strings.NewReader(string(jsonData)))
    if resp != nil {
        resp.Body.Close()
    }
    
    fmt.Println("3. Scaling to 3 replicas...")
    scaleReq := ScaleRequest{
        ServiceName: "payload",
        Replicas:    3,
    }
    
    jsonData, _ = json.Marshal(scaleReq)
    resp, _ = http.Post(controllerURL+"/scale", "application/json", 
        strings.NewReader(string(jsonData)))
    if resp != nil {
        resp.Body.Close()
    }
    
    time.Sleep(5 * time.Second)
    printStatus(controllerURL)
    
    fmt.Println("4. Scaling down to 1 replica...")
    scaleReq.Replicas = 1
    jsonData, _ = json.Marshal(scaleReq)
    resp, _ = http.Post(controllerURL+"/scale", "application/json", 
        strings.NewReader(string(jsonData)))
    if resp != nil {
        resp.Body.Close()
    }
    
    time.Sleep(5 * time.Second)
    printStatus(controllerURL)
    
    fmt.Println("5. Scaling up to 5 replicas...")
    scaleReq.Replicas = 5
    jsonData, _ = json.Marshal(scaleReq)
    resp, _ = http.Post(controllerURL+"/scale", "application/json", 
        strings.NewReader(string(jsonData)))
    if resp != nil {
        resp.Body.Close()
    }
    
    time.Sleep(5 * time.Second)
    printStatus(controllerURL)
    
    fmt.Println("Test completed!")
}