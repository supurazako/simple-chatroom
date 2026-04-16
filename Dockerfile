FROM node:22-alpine AS frontend-build

WORKDIR /frontend

COPY frontend/package.json ./
COPY frontend/package-lock.json ./
RUN npm ci

COPY frontend ./
RUN npm run build

FROM golang:1.24.2-alpine AS build

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .
RUN go build -o /simple-chat .

FROM alpine:3.21

WORKDIR /app

COPY --from=build /simple-chat /usr/local/bin/simple-chat
COPY --from=frontend-build /frontend/dist ./frontend/dist

EXPOSE 8080

CMD ["simple-chat"]
