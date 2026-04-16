FROM golang:1.24.2-alpine AS build

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN go build -o /simple-chat .

FROM alpine:3.21

WORKDIR /app

COPY --from=build /simple-chat /usr/local/bin/simple-chat
COPY --from=build /app/web ./web

EXPOSE 8080

CMD ["simple-chat"]
