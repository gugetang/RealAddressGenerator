FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod main.go index.html ./
COPY data ./data
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=build /app /usr/local/bin/app
ENV PORT=6700
EXPOSE 6700
CMD ["app"]
