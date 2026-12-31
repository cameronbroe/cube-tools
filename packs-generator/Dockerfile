FROM golang:1.26.4 AS build

WORKDIR /project

COPY go.mod *.go ./
RUN CGO_ENABLED=0 go build -o app .

# Static image with CA certificates, needed for HTTPS calls to CubeCobra
FROM gcr.io/distroless/static-debian12:nonroot
LABEL authors="cameronroe"

COPY --from=build /project/app /app

ENTRYPOINT ["/app"]
