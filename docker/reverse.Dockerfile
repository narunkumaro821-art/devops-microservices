
ARG GO_IMAGE=golang:1.27.5

FROM ${GO_IMAGE} AS build

WORKDIR /src

# Copy only the files needed to build Reverse.
COPY go.mod ./
COPY internal/service/handlers.go ./internal/service/
COPY internal/service/upstream.go ./internal/service/
COPY internal/service/server.go ./internal/service/
COPY cmd/reverse/ ./cmd/reverse/

# Compile a static Linux binary.
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false \
    -ldflags="-s -w" -o /out/reverse ./cmd/reverse

# Minimal runtime image.
FROM scratch

COPY --from=build /out/reverse /reverse

USER 65532:65532

EXPOSE 8417

ENTRYPOINT ["/reverse"]
