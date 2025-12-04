#!/bin/bash

# Установка Go
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Создание директорий
mkdir -p ~/cluster-manager/{controller,agent,payload,common,client}

# Копирование файлов (предполагается, что они уже есть)
# Здесь должен быть код копирования всех .go файлов в соответствующие директории

# Компиляция
cd ~/cluster-manager
go mod init cluster-manager

cd controller
go build -o controller-app

cd ../agent
go build -o agent-app

cd ../payload
go build -o payload-app

cd ../client
go build -o test-client