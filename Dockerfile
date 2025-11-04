# syntax=docker/dockerfile:1
FROM golang:1.22 AS build

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

RUN go build -o sensor-api .

# --- Runtime image ---
FROM gcr.io/distroless/base-debian12

WORKDIR /app
COPY --from=build /app/sensor-api /app/sensor-api

EXPOSE 8080
ENTRYPOINT ["/app/sensor-api"]
