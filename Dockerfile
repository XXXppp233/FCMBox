FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY  go.mod .
RUN go mod download

COPY *.go .

RUN go build -o /app/bin/app

FROM alpine:3.18

COPY --from=builder /app/bin/app /app/bin/app

CMD [ "/app/bin/app" ]



