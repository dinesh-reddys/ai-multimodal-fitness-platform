FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/fitai-api ./cmd/api

FROM alpine:3.20
RUN adduser -D -H fitai
USER fitai
COPY --from=build /out/fitai-api /fitai-api
EXPOSE 8080
ENTRYPOINT ["/fitai-api"]
