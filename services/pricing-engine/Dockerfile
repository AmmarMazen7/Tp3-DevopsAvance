FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /out/pricing-engine .

FROM alpine:3.20
COPY --from=build /out/pricing-engine /usr/local/bin/pricing-engine
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/pricing-engine"]