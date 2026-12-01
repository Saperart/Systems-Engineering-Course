# Build all three targets from their Go sources. No host Go installation required.
ARG GO_IMAGE=golang:1.25-alpine
ARG RUNTIME_IMAGE=alpine:3.23

FROM ${GO_IMAGE} AS deps
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify

FROM deps AS build-stay
COPY pkg ./pkg
COPY stay ./stay
RUN CGO_ENABLED=0 go build \
    -mod=readonly -trimpath -ldflags='-s -w' \
    -o /out/stay ./stay/cmd/stay

FROM deps AS build-identity
COPY pkg ./pkg
COPY identity ./identity
RUN CGO_ENABLED=0 go build \
    -mod=readonly -trimpath -ldflags='-s -w' \
    -o /out/identity ./identity/cmd/identity

FROM deps AS build-admin
COPY pkg ./pkg
COPY tools/admin ./tools/admin
RUN CGO_ENABLED=0 go build \
    -mod=readonly -trimpath -ldflags='-s -w' \
    -o /out/admin ./tools/admin

FROM ${RUNTIME_IMAGE} AS runtime
WORKDIR /app
USER 65532:65532

FROM runtime AS stay
COPY --from=build-stay /out/stay /app/stay
ENTRYPOINT ["/app/stay"]

FROM runtime AS identity
COPY --from=build-identity /out/identity /app/identity
ENTRYPOINT ["/app/identity"]

FROM runtime AS admin
COPY --from=build-admin /out/admin /app/admin
COPY --chmod=a=rX migrations/ /app/migrations/
ENTRYPOINT ["/app/admin"]
CMD ["migrate"]
