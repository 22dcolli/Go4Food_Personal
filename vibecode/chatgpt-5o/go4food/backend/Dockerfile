FROM golang:1.22-alpine

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go mod tidy && go build -o /go4food ./cmd/api


EXPOSE 8080
CMD ["/go4food"]
