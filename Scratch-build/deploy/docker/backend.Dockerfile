# Dev image: server + seed binaries. Build context = repo root.
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server \
 && CGO_ENABLED=0 go build -o /out/seed ./cmd/seed

FROM alpine:3.20
# tzdata: institution validation needs IANA zones (e.g. Asia/Kolkata).
RUN apk add --no-cache tzdata
# alpine (not distroless) so busybox wget is available for the compose healthcheck.
COPY --from=build /out/server /out/seed /
# cmd/server locates migrations by walking up from cwd to a dir holding go.mod + migrations/.
WORKDIR /app
COPY go.mod ./
COPY migrations ./migrations
EXPOSE 8080
ENTRYPOINT ["/server"]
