package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "math/rand"
    "net/http"
    "strings"
    "sync"
    "time"
)

// Структуры для контроллера
type ServiceConfig struct {
    Name        string            `json:"name"`
    Command     string            `json:"command"`
    Args        []string          `json:"args"`
    Env         map[string]string `json:"env"`
    Port        int               `json:"port"`
    HealthCheck string            `json:"health_check"`
}

type ServiceInstance struct {
    ID          string `json:"id"`
    Host        string `json:"host"`
    Port        int    `json:"port"`
    Status      string `json:"status"`
    StartedAt   string `json:"started_at"`
    PID         int    `json:"pid"`
    ServiceName string `json:"service_name"`
}

type AgentInfo struct {
    Host     string `json:"host"`
    Port     int    `json:"port"`
    Status   string `json:"status"`
    LastSeen string `json:"last_seen"`
}

type ScaleRequest struct {
    ServiceName string `json:"service_name"`
    Replicas    int    `json:"replicas"`
}

type StartServiceRequest struct {
    ServiceName string       `json:"service_name"`
    Config      ServiceConfig `json:"config"`
    InstanceID  string       `json:"instance_id"`
}

type Controller struct {
    Agents          map[string]*AgentInfo
    Services        map[string][]*ServiceInstance
    DesiredReplicas map[string]int
    ServiceConfigs  map[string]ServiceConfig
    mu              sync.RWMutex
    nextPort        int
}

func (c *Controller) registerAgentHandler(w http.ResponseWriter, r *http.Request) {
    var agent AgentInfo
    if err := json.NewDecoder(r.Body).Decode(&agent); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    c.mu.Lock()
    agent.LastSeen = time.Now().Format(time.RFC3339)
    agent.Status = "healthy"
    c.Agents[agent.Host] = &agent
    c.mu.Unlock()
    
    log.Printf("✅ Agent registered: %s:%d", agent.Host, agent.Port)
    fmt.Fprintf(w, "Agent registered successfully")
}

func (c *Controller) scaleHandler(w http.ResponseWriter, r *http.Request) {
    var req ScaleRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    c.mu.Lock()
    c.DesiredReplicas[req.ServiceName] = req.Replicas
    c.mu.Unlock()
    
    log.Printf("📈 Scaling %s to %d replicas", req.ServiceName, req.Replicas)
    
    // Запускаем реконсиляцию в фоне
    go c.reconcileServices(req.ServiceName)
    
    response := map[string]interface{}{
        "message":      fmt.Sprintf("Scaling request accepted for %s to %d replicas", req.ServiceName, req.Replicas),
        "service_name": req.ServiceName,
        "replicas":     req.Replicas,
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (c *Controller) statusHandler(w http.ResponseWriter, r *http.Request) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    var allInstances []ServiceInstance
    total := 0
    healthy := 0
    
    for _, instances := range c.Services {
        for _, inst := range instances {
            allInstances = append(allInstances, *inst)
            total++
            if inst.Status == "healthy" {
                healthy++
            }
        }
    }
    
    agents := make([]AgentInfo, 0, len(c.Agents))
    for _, agent := range c.Agents {
        agents = append(agents, *agent)
    }
    
    desired := 0
    for _, reps := range c.DesiredReplicas {
        desired += reps
    }
    
    status := map[string]interface{}{
        "total_instances":  total,
        "healthy":          healthy,
        "unhealthy":        total - healthy,
        "agents":           agents,
        "instances":        allInstances,
        "desired_replicas": desired,
        "timestamp":        time.Now().Format(time.RFC3339),
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(status)
}

func (c *Controller) addServiceConfigHandler(w http.ResponseWriter, r *http.Request) {
    var config ServiceConfig
    if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    c.mu.Lock()
    c.ServiceConfigs[config.Name] = config
    c.mu.Unlock()
    
    response := map[string]interface{}{
        "message": fmt.Sprintf("Service config added for %s", config.Name),
        "config":  config,
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (c *Controller) updateInstanceStatus(instanceID, status string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    for _, instances := range c.Services {
        for _, inst := range instances {
            if inst.ID == instanceID {
                inst.Status = status
                return
            }
        }
    }
}

func (c *Controller) reconcileServices(serviceName string) {
    c.mu.RLock()
    desired := c.DesiredReplicas[serviceName]
    config, hasConfig := c.ServiceConfigs[serviceName]
    c.mu.RUnlock()
    
    if !hasConfig {
        log.Printf("⚠️ No config found for service: %s", serviceName)
        return
    }
    
    current := c.getRunningInstances(serviceName)
    
    log.Printf("🔄 Reconciling %s: current=%d, desired=%d", serviceName, len(current), desired)
    
    if len(current) < desired {
        c.scaleUp(serviceName, config, desired-len(current))
    } else if len(current) > desired {
        c.scaleDown(serviceName, len(current)-desired)
    }
    
    c.healthCheckAll()
}

func (c *Controller) getRunningInstances(serviceName string) []*ServiceInstance {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    return c.Services[serviceName]
}

func (c *Controller) scaleUp(serviceName string, config ServiceConfig, count int) {
    c.mu.RLock()
    agents := make([]*AgentInfo, 0, len(c.Agents))
    for _, agent := range c.Agents {
        if agent.Status == "healthy" {
            agents = append(agents, agent)
        }
    }
    c.mu.RUnlock()
    
    if len(agents) == 0 {
        log.Println("❌ No healthy agents available for scaling")
        return
    }
    
    log.Printf("📈 Scaling up %s by %d instances", serviceName, count)
    
    for i := 0; i < count; i++ {
        agent := agents[i%len(agents)]
        
        instanceID := fmt.Sprintf("%s-%d-%d", serviceName, time.Now().Unix(), i)
        
        req := StartServiceRequest{
            ServiceName: serviceName,
            Config:      config,
            InstanceID:  instanceID,
        }
        
        url := fmt.Sprintf("http://%s:%d/start", agent.Host, agent.Port)
        
        // Используем простой HTTP клиент
        jsonData, _ := json.Marshal(req)
        resp, err := http.Post(url, "application/json", strings.NewReader(string(jsonData)))
        if err != nil {
            log.Printf("❌ Failed to start service on %s: %v", agent.Host, err)
            continue
        }
        
        if resp.StatusCode == http.StatusOK {
            c.mu.Lock()
            c.nextPort++
            port := c.nextPort
            instance := &ServiceInstance{
                ID:          instanceID,
                Host:        agent.Host,
                Port:        port,
                Status:      "starting",
                StartedAt:   time.Now().Format(time.RFC3339),
                PID:         rand.Intn(10000),
                ServiceName: serviceName,
            }
            c.Services[serviceName] = append(c.Services[serviceName], instance)
            c.mu.Unlock()
            
            log.Printf("✅ Started instance %s on %s", instanceID, agent.Host)
            
            go c.monitorInstance(instanceID, agent.Host, port)
        }
        resp.Body.Close()
    }
}

func (c *Controller) scaleDown(serviceName string, count int) {
    c.mu.Lock()
    instances := c.Services[serviceName]
    if len(instances) == 0 {
        c.mu.Unlock()
        return
    }
    
    log.Printf("📉 Scaling down %s by %d instances", serviceName, count)
    
    toRemove := count
    if toRemove > len(instances) {
        toRemove = len(instances)
    }
    
    for i := 0; i < toRemove; i++ {
        instance := instances[i]
        
        // Удаляем из списка
        for idx, inst := range c.Services[serviceName] {
            if inst.ID == instance.ID {
                c.Services[serviceName] = append(c.Services[serviceName][:idx], 
                    c.Services[serviceName][idx+1:]...)
                break
            }
        }
        
        // Останавливаем на агенте
        go func(inst *ServiceInstance) {
            url := fmt.Sprintf("http://%s:%d/stop?id=%s", inst.Host, 9000, inst.ID)
            http.Get(url)
            log.Printf("🛑 Stopped instance %s on %s", inst.ID, inst.Host)
        }(instance)
    }
    c.mu.Unlock()
}

func (c *Controller) monitorInstance(instanceID, host string, port int) {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ctx.Done():
            c.updateInstanceStatus(instanceID, "failed")
            return
        case <-ticker.C:
            url := fmt.Sprintf("http://%s:%d/health", host, port)
            resp, err := http.Get(url)
            if err == nil && resp.StatusCode == http.StatusOK {
                c.updateInstanceStatus(instanceID, "healthy")
                resp.Body.Close()
            } else {
                c.updateInstanceStatus(instanceID, "unhealthy")
            }
        }
    }
}

func (c *Controller) healthCheckAll() {
    ticker := time.NewTicker(10 * time.Second)
    go func() {
        for range ticker.C {
            c.mu.RLock()
            agentsToCheck := make([]*AgentInfo, 0, len(c.Agents))
            for _, agent := range c.Agents {
                agentsToCheck = append(agentsToCheck, agent)
            }
            c.mu.RUnlock()
            
            for _, agent := range agentsToCheck {
                url := fmt.Sprintf("http://%s:%d/health", agent.Host, agent.Port)
                resp, err := http.Get(url)
                if err != nil || resp.StatusCode != http.StatusOK {
                    c.mu.Lock()
                    if a, exists := c.Agents[agent.Host]; exists {
                        a.Status = "unhealthy"
                        log.Printf("⚠️ Agent %s:%d is unhealthy", agent.Host, agent.Port)
                    }
                    c.mu.Unlock()
                } else {
                    c.mu.Lock()
                    if a, exists := c.Agents[agent.Host]; exists {
                        a.Status = "healthy"
                        a.LastSeen = time.Now().Format(time.RFC3339)
                    }
                    c.mu.Unlock()
                    resp.Body.Close()
                }
            }
            
            // Ресинхронизация желаемого состояния
            for serviceName := range c.DesiredReplicas {
                go c.reconcileServices(serviceName)
            }
        }
    }()
}