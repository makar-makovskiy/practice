package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "os/exec"
    "sync"
    "time"
)

// Структуры для общих типов
type ServiceConfig struct {
    Name        string            `json:"name"`
    Command     string            `json:"command"`
    Args        []string          `json:"args"`
    Env         map[string]string `json:"env"`
    Port        int               `json:"port"`
    HealthCheck string            `json:"health_check"`
}

type StartServiceRequest struct {
    ServiceName string       `json:"service_name"`
    Config      ServiceConfig `json:"config"`
    InstanceID  string       `json:"instance_id"`
}

type Agent struct {
    Host     string
    Port     int
    Services map[string]*ServiceProcess
    mu       sync.RWMutex
}

type ServiceProcess struct {
    ID        string
    Cmd       *exec.Cmd
    PID       int
    Port      int
    StartedAt time.Time
    Config    ServiceConfig
}

func (a *Agent) startServiceHandler(w http.ResponseWriter, r *http.Request) {
    var req StartServiceRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    a.mu.Lock()
    defer a.mu.Unlock()

    // Если порт не указан в конфиге, используем случайный
    port := req.Config.Port
    if port == 0 {
        port = 8080 + len(a.Services) // Простой способ получить уникальный порт
    }

    // Подготавливаем команду для запуска
    cmd := exec.Command(req.Config.Command, req.Config.Args...)
    
    // Настройка переменных окружения
    cmd.Env = os.Environ()
    for k, v := range req.Config.Env {
        cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
    }

    // Запускаем процесс
    if err := cmd.Start(); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // Сохраняем информацию о процессе
    proc := &ServiceProcess{
        ID:        req.InstanceID,
        Cmd:       cmd,
        PID:       cmd.Process.Pid,
        Port:      port,
        StartedAt: time.Now(),
        Config:    req.Config,
    }

    a.Services[req.InstanceID] = proc

    // Возвращаем ответ
    response := map[string]interface{}{
        "id":        req.InstanceID,
        "pid":       cmd.Process.Pid,
        "host":      a.Host,
        "port":      port,
        "startedAt": time.Now().Format(time.RFC3339),
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)

    // Запускаем горутину для отслеживания завершения процесса
    go func() {
        cmd.Wait()
        a.mu.Lock()
        delete(a.Services, req.InstanceID)
        a.mu.Unlock()
        log.Printf("Service %s (PID: %d) stopped", req.InstanceID, proc.PID)
    }()
}

func (a *Agent) stopServiceHandler(w http.ResponseWriter, r *http.Request) {
    instanceID := r.URL.Query().Get("id")
    if instanceID == "" {
        http.Error(w, "Missing 'id' parameter", http.StatusBadRequest)
        return
    }

    a.mu.Lock()
    defer a.mu.Unlock()

    proc, exists := a.Services[instanceID]
    if !exists {
        http.Error(w, "Service not found", http.StatusNotFound)
        return
    }

    // Останавливаем процесс
    if err := proc.Cmd.Process.Kill(); err != nil {
        http.Error(w, fmt.Sprintf("Failed to stop service: %v", err), http.StatusInternalServerError)
        return
    }

    delete(a.Services, instanceID)
    
    response := map[string]interface{}{
        "message": fmt.Sprintf("Service %s stopped successfully", instanceID),
        "id":      instanceID,
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (a *Agent) listServicesHandler(w http.ResponseWriter, r *http.Request) {
    a.mu.RLock()
    defer a.mu.RUnlock()

    services := make([]map[string]interface{}, 0, len(a.Services))
    for id, proc := range a.Services {
        serviceInfo := map[string]interface{}{
            "id":         id,
            "pid":        proc.PID,
            "port":       proc.Port,
            "started_at": proc.StartedAt.Format(time.RFC3339),
            "uptime":     time.Since(proc.StartedAt).String(),
            "name":       proc.Config.Name,
            "status":     "running",
        }
        services = append(services, serviceInfo)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "host":     a.Host,
        "port":     a.Port,
        "services": services,
        "count":    len(services),
    })
}

func (a *Agent) healthHandler(w http.ResponseWriter, r *http.Request) {
    a.mu.RLock()
    serviceCount := len(a.Services)
    a.mu.RUnlock()

    response := map[string]interface{}{
        "host":       a.Host,
        "port":       a.Port,
        "status":     "healthy",
        "services":   serviceCount,
        "timestamp":  time.Now().Format(time.RFC3339),
        "agent_type": "worker",
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}