# Используем официальный образ Go для сборки
FROM golang:1.24-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Устанавливаем зависимости для CGO
RUN apk add --no-cache gcc musl-dev

# Копируем go.mod и go.sum для загрузки зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь код
COPY . .

# Компилируем приложение
RUN CGO_ENABLED=1 GOOS=linux go build -o forum ./cmd/forum/main.go

# Используем минимальный образ для запуска
FROM alpine:latest

# Устанавливаем зависимости для SQLite и Bash
RUN apk add --no-cache sqlite-libs bash

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем скомпилированный бинарник из стадии сборки
COPY --from=builder /app/forum .

# Копируем статические файлы и шаблоны
COPY --from=builder /app/web ./web

# Копируем SQLite базу (если она уже создана)
COPY --from=builder /app/forum.db ./forum.db

# Копируем папку migrations
COPY --from=builder /app/migrations ./migrations

# Метаданные
LABEL maintainer="omniscient" \
      version="1.0" \
      description="Forum" 

# Открываем порт
EXPOSE 8080

# Запуск приложения
CMD ["./forum"]