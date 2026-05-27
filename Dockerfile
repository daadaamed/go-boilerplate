FROM 905496359661.dkr.ecr.eu-central-1.amazonaws.com/golang:1.22.2-alpine3.19 AS base
WORKDIR /go/gitlab.com/heex/backend/recording-service

COPY ./go.* ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=0 go build -o recording-service cmd/recording-service/main.go

FROM alpine:latest as runtime

COPY --from=base /go/gitlab.com/heex/backend/recording-service/recording-service /app/recording-service
COPY --from=base /go/gitlab.com/heex/backend/recording-service/files ./files

RUN chmod -R 777 /app/recording-service

EXPOSE 8080

ENTRYPOINT ["/app/recording-service"]
