#!/bin/bash
set -euo pipefail

REMOTE_DIR="Progects/Test"
REMOTE_SYSTEM_DIR="/etc/systemd/system"
URL_APP="https://192.168.37.131/api/health"

echo "Компилирую программу в бинарный файл..."
if ! GOOS="linux" GOARCH="amd64" CGO_ENABLED="0" go build -o myapp; then
    echo "Ошибка компиляции!"
    exit 1
fi
echo "Сборка завершена"
echo "------------------------------------------"
echo "Копирую новый файл на сервер..."
if ! scp -q myapp myappserver:$REMOTE_DIR/myapp.new; then
    echo "Ошибка копирования!"
    exit 1
fi
ssh myappserver "bash -s" -- "$REMOTE_DIR" << 'EOF'
    DIR="$1"
    if [ -f $DIR/myapp ]; then
        cp "$DIR/myapp" "$DIR/myapp.bak";
    fi
    chmod +x "$DIR/myapp.new"
    mv "$DIR/myapp.new" "$DIR/myapp";
EOF
rm -f myapp
echo "Готово"
echo "------------------------------------------"
echo "Настраиваю и перезапускаю юнит systemd..."
ssh myappserver "bash -s" -- "$REMOTE_DIR" "$REMOTE_SYSTEM_DIR" << 'EOF'
    DIR="$1"
    SYSTEM_DIR="$2"
    if [ -f "$DIR/myapp" ]; then
        if [ ! -f "$SYSTEM_DIR/myapp.service" ]; then
            sudo tee "$SYSTEM_DIR/myapp.service" > /dev/null << SERVICE_EOF
[Unit]
Description=My Go Application
After=network.target

[Service]
User=alex
WorkingDirectory=/home/alex/$DIR
ExecStart=/home/alex/$DIR/myapp
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
SERVICE_EOF
            sudo systemctl daemon-reload
            sudo systemctl enable myapp
        fi
        sudo systemctl restart myapp
    fi
EOF
echo "Готово"
echo "------------------------------------------"
echo "Проверяю страницу..."
if ! curl -sfk --retry 5 --retry-delay 1 --retry-connrefused "$URL_APP" > /dev/null; then
    echo "Приложение не отвечает. Выполняю откат к предыдущей версии..."
    ssh myappserver "bash -s" -- "$REMOTE_DIR" << 'EOF'
        DIR="$1"
        if [ -f $DIR/myapp.bak ]; then
            mv "$DIR/myapp.bak" "$DIR/myapp";
            sudo systemctl restart myapp
        fi
EOF
    exit 1
fi
echo "Деплой успешно завершён, сервис работает!"
echo "------------------------------------------"