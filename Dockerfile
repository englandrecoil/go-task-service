FROM golang:1.24 AS builder

WORKDIR /build
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o task-service ./cmd/server

FROM gcr.io/distroless/base-debian12
WORKDIR /build
COPY --from=builder /build/task-service ./task-service
CMD [ "/build/task-service" ]