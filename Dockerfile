FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bootstrap main.go

FROM scratch
COPY --from=builder /app/bootstrap /bootstrap
EXPOSE 80
ENTRYPOINT [ "/bootstrap" ]