#!/bin/bash

# Запуск контроллера
cd ~/cluster-manager/controller
./controller-app -port=8000 > controller.log 2>&1 &

# Запуск агентов (на разных хостах это будет разный IP)
cd ~/cluster-manager/agent
./agent-app -host=localhost -port=9000 > agent1.log 2>&1 &
./agent-app -host=localhost -port=9001 > agent2.log 2>&1 &

# Регистрация агентов
sleep 2
curl -X POST http://localhost:8000/register \
  -H "Content-Type: application/json" \
  -d '{"host":"localhost","port":9000,"status":"healthy"}'

curl -X POST http://localhost:8000/register \
  -H "Content-Type: application/json" \
  -d '{"host":"localhost","port":9001,"status":"healthy"}'

echo "Deployment completed!"