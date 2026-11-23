FROM golang:1.24-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /api .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D app
USER app
COPY --from=build /api /usr/local/bin/api
EXPOSE 8000
CMD ["api"]
