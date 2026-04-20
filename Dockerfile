FROM golang:1.23-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/pacu ./cmd/pacu

FROM alpine:3.20

RUN adduser -D -g '' pacu

WORKDIR /app

COPY --from=build /out/pacu /app/pacu

USER pacu

CMD ["/app/pacu"]
