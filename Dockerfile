FROM golang:alpine AS builder

RUN apk add --no-cache git

ARG SERVICE_NAME=core
ARG SERVICE_HOST
ARG SERVICE_PORT
ARG GITHUB_TOKEN

ENV SERVICE_NAME=${SERVICE_NAME}
ENV SERVICE_HOST=${SERVICE_HOST}
ENV SERVICE_PORT=${SERVICE_PORT}
ENV GITHUB_TOKEN=${GITHUB_TOKEN}

RUN echo "Building image for: ${SERVICE_NAME}"

# Private dependencies
ENV GOPRIVATE=github.com/natserract/mini-evv-logger

# Making sure that dependency is not touched
ENV GOFLAGS="-mod=readonly"

RUN git config --global --add url."https://${GITHUB_TOKEN}:@github.com/natserract".insteadOf "https://github.com/natserract"

WORKDIR /service
COPY .env .env

RUN go mod init ${GOPRIVATE}

COPY schema ./schema
COPY . .

RUN go mod tidy
RUN CGO_ENABLED=0 go build -ldflags="-w -s" -o main ./main.go

FROM gcr.io/distroless/base-debian11
ENV APP_ENV=production


WORKDIR /service
COPY --from=builder /service/.env .env
COPY --from=builder /service/main .

EXPOSE $SERVICE_PORT

CMD ["./main"]
