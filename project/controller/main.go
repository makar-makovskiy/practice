package main

import (
    "flag"
    "fmt"
    "log"
    "net/http"
)

func main() {
    port := flag.Int("port", 8000, "Controller port")
    flag.Parse()
    
    // Создаем контроллер
    controller := &Controller{
        Agents:          make(map[string]*AgentInfo),
        Services:        make(map[string][]*ServiceInstance),
        DesiredReplicas: make(map[string]int),
        ServiceConfigs:  make(map[string]ServiceConfig),
        nextPort:        10000,
    }
    
    // Настройка маршрутов
    http.HandleFunc("/register", controller.registerAgentHandler)
    http.HandleFunc("/scale", controller.scaleHandler)
    http.HandleFunc("/status", controller.statusHandler)
    http.HandleFunc("/config", controller.addServiceConfigHandler)
    
    addr := fmt.Sprintf(":%d", *port)
    log.Printf("🎮 Controller starting on port %d", *port)
    log.Printf("📡 Endpoints:")
    log.Printf("  POST   :%d/register - Register agent", *port)
    log.Printf("  POST   :%d/scale - Scale service", *port)
    log.Printf("  GET    :%d/status - Cluster status", *port)
    log.Printf("  POST   :%d/config - Add service config", *port)
    
    // Запускаем проверку здоровья в фоне
    go controller.healthCheckAll()
    
    if err := http.ListenAndServe(addr, nil); err != nil {
        log.Fatalf("❌ Failed to start controller: %v", err)
    }
}