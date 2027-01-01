FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app . && mkdir /data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /app /app
COPY --from=build --chown=nonroot:nonroot /data /data
ENV ADDR=0.0.0.0:8080 DATA_DIR=/data
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/app"]
