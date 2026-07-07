# Stage 1: build the frontend
FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: build the Go binary with the frontend embedded
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist internal/webdist/dist
RUN CGO_ENABLED=0 go build -tags embedweb -o /speakeasy ./cmd/speakeasy

# Stage 3: minimal runtime
FROM gcr.io/distroless/static-debian12
COPY --from=build /speakeasy /speakeasy
EXPOSE 8080
ENV SPEAKEASY_ENV=prod
ENTRYPOINT ["/speakeasy"]
