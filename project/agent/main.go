package main

import (
    "flag"
    "fmt"
    "log"
    "net/http"
)

func main() {
    host := flag.String("host", "localhost", "Agent host")
    port := flag.Int("port", 9000, "Agent port")
    flag.Parse()
    
    agent := &Agent{
        Host:     *host,
        Port:     *port,
        Services: make(map[string]*ServiceProcess),
    }
    
    http.HandleFunc("/start", agent.startServiceHandler)
    http.HandleFunc("/stop", agent.stopServiceHandler)
    http.HandleFunc("/list", agent.listServicesHandler)
    http.HandleFunc("/health", agent.healthHandler)
    
    addr := fmt.Sprintf(":%d", *port)
    log.Printf("Agent starting on %s:%d", *host, *port)
    
    if err := http.ListenAndServe(addr, nil); err != nil {
        log.Fatal(err)
    }
}