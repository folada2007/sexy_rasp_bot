#!/bin/bash
echo "запуск деплоя"

echo "сборка"
go build -o main cmd/bot/main.go || exit 1

echo "копирование на сервер"
scp main rasp_time.json root@45.114.62.32:/opt/telegram-bot/ || exit 1

echo "перезапуск сервиса"
ssh root@45.114.62.32 "
echo '1. сервис стоп'
sudo systemctl stop telegram-bot.service 2>/dev/null || true

echo '2. настройка прав'
sudo chown telegrambot:telegrambot /opt/telegram-bot/main
sudo chmod 750 /opt/telegram-bot/main

echo '3. запуск сервиса'
sudo systemctl start telegram-bot.service

echo '4. проверка статуса'
sleep 3
sudo systemctl status telegram-bot.service --no-pager
"

echo "успех"
