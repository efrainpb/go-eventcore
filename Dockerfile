# syntax=docker/dockerfile:1
FROM golang:1.20 AS build
WORKDIR /src

COPY . .
RUN go mod download -x

RUN CGO_ENABLED=0 go build -o /bin/app .

FROM alpine:latest AS final

COPY --from=build /bin/app /bin/

EXPOSE 8080

ENTRYPOINT [ "/bin/app" ]
