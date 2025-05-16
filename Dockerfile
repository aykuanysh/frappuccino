FROM golang:1.23

WORKDIR /app

# Только go.mod — если go.sum отсутствует
COPY go.mod ./
RUN go mod tidy

COPY . .

WORKDIR /app/cmd
RUN go build -o /app/main .

EXPOSE 8080
CMD ["/app/main", "--port", "8080"]
