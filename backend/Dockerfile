FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/importlegacy ./cmd/importlegacy
RUN mkdir -p /out/media && chown 65532:65532 /out/media

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
COPY --from=build /out/importlegacy /importlegacy
COPY --from=build --chown=nonroot:nonroot /out/media /data/media
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
