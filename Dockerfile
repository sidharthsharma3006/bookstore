FROM golang:1.24.2-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o main .
CMD ["./main"]
