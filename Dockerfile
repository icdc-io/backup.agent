ARG CR_SERVER
LABEL author1="icdc@ibagroup.eu" \
      author2="ahrechushkin@ibagroup.eu"

FROM ${CR_SERVER:-docker.io}/golang:1.25.3-alpine

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN apk add --no-cache gcc musl-dev

RUN CGO_ENABLED=1 go build -o build/backup-agent ./cmd/backup-agent.go

CMD ["./build/backup-agent"]
