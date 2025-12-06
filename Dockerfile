FROM golang:1.25-alpine

WORKDIR /app

# Install dependencies needed for air, git, curl, wget
RUN apk add --no-cache git curl wget

# Install air for live reload
RUN go install github.com/air-verse/air@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .
EXPOSE 8080

CMD ["air", "-c", ".air.toml"]