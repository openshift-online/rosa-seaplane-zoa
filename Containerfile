FROM registry.access.redhat.com/hi/go:latest-fips-builder@sha256:8226f070f19a5351e7ecf4e2b0af7642a818bd12d77b42c685292620d6fa71dd AS builder
ARG TARGETOS=linux
ARG TARGETARCH=amd64
USER 0
RUN mkdir -p /workspace && chown 1001:0 /workspace
USER 1001

WORKDIR /workspace
ENV GOCACHE=/workspace/.cache/go-build

COPY go.mod go.sum ./
RUN go mod download
COPY . .

USER 0
RUN git config --global --add safe.directory /workspace && \
    ZOA_VERSION=$(grep '^VERSION ' Makefile | sed -n 's/^VERSION[[:space:]]*=[[:space:]]*//p' | head -1) && \
    GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown") && \
    BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ) && \
    VERSION_PKG="github.com/openshift-online/rosa-seaplane-zoa/internal/version" && \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -buildvcs=false \
    -ldflags="-w -s -X ${VERSION_PKG}.Version=${ZOA_VERSION} -X ${VERSION_PKG}.GitCommit=${GIT_COMMIT} -X ${VERSION_PKG}.BuildDate=${BUILD_DATE}" \
    -o /workspace/zoa-lambda ./cmd/zoa-lambda/

FROM registry.access.redhat.com/hi/go:latest-fips@sha256:b0856f40b8b34a5289830bddfa61c9bbbaf29e798086bda45a864ceee380e25d

ARG VERSION=0.0.1
ARG RELEASE=1

LABEL name="zoa-lambda" \
      vendor="Red Hat, Inc." \
      version="${VERSION}" \
      release="${RELEASE}" \
      summary="ZOA Lambda function" \
      description="Minimal Lambda image for ZOA API, Worker, and Access" \
      io.k8s.display-name="zoa-lambda" \
      io.k8s.description="ZOA Lambda function for API, Worker, and Access (HANDLER_MODE)" \
      com.redhat.component="zoa-lambda-container" \
      distribution-scope="public" \
      url="https://github.com/openshift-online/rosa-seaplane-zoa"

COPY --from=builder /workspace/zoa-lambda /usr/local/bin/zoa-lambda

USER 65534:65534

ENTRYPOINT ["/usr/local/bin/zoa-lambda"]
