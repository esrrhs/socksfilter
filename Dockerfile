# Build stage
FROM golang:alpine AS build-env

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o socksfilter .

# Final stage
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=build-env /app/socksfilter /app/socksfilter
# 不内置任何规则/GeoIP 数据：运行时通过 -v 挂载自己的文件并用 -file / -direct_domains 指定

EXPOSE 1080

ENTRYPOINT ["/app/socksfilter"]
CMD ["-h"]
