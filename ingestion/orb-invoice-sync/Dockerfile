# Pinned to the toolchain go.mod requires. Bump both together: a base image
# older than the go directive fails the build outright, which is the failure
# mode you want over silently compiling against something else.
FROM golang:1.26-bookworm AS build

WORKDIR /src

# Dependencies first, so a code-only change reuses the cached layer.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Static binary: the runtime image has no libc to link against.
RUN CGO_ENABLED=0 go build -trimpath -o /out/orb-invoice-sync .

# Distroless rather than the build image: no shell, no package manager, and a
# nonroot user by default. It carries CA certificates, which this needs for
# both the Orb API and BigQuery.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/orb-invoice-sync /orb-invoice-sync

ENTRYPOINT ["/orb-invoice-sync"]
