FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /server .

FROM alpine:3.20

RUN apk add --no-cache \
    python3 \
    nodejs \
    npm \
    go \
    coreutils \
    bash

RUN npm install -g tsx

COPY --from=builder /server /server

EXPOSE 25101
CMD ["/server"]
