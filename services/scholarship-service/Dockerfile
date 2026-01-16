# Pakai base image Golang
FROM golang:1.20-alpine

# Set folder kerja
WORKDIR /app

# Copy file kode
COPY . .

# Download library yang ada di go.mod
RUN go mod tidy

# Build aplikasinya jadi file binary namanya "main"
RUN go build -o main .

# Buka port 3002
EXPOSE 3002

# Jalankan file binary tadi
CMD ["./main"]