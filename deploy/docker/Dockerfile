# F12 images. Build from the repository root:
#   docker build -f deploy/docker/Dockerfile --target aio -t f12-aio .
# Targets: aio (everything), control-plane (settings, no traffic), data-plane (traffic only), and
# package (the files of aio, for deploy/lxc).
# Envoy and its WAF module need glibc. The base is plain distroless rather than Envoy's own image,
# which lags behind on security fixes for glibc.

FROM --platform=$BUILDPLATFORM node:24.24.0-alpine3.25@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS web
WORKDIR /web
COPY web/package.json web/package-lock.json web/.npmrc ./
RUN npm ci --no-audit
COPY web .
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /web/dist web/dist
ARG TARGETOS TARGETARCH
# Only for tests: another version number and a throw-away release key.
ARG F12_VERSION="" F12_RELEASE_KEYS=""
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH scripts/build.sh /out f12 f12-launcher \
 && echo "${F12_VERSION:-$(cat VERSION)}" >/out/VERSION && cp ENGINE /out/ \
 && mkdir -p /empty/data /empty/run /empty/join

# The attack filter is a library for Envoy and needs cgo, unlike everything else.
FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS filter
ARG BUILDARCH TARGETARCH
# hadolint ignore=DL3008
RUN if [ "$BUILDARCH" != "$TARGETARCH" ]; then \
      case "$TARGETARCH" in amd64) target=x86-64-linux-gnu;; arm64) target=aarch64-linux-gnu;; *) exit 1;; esac; \
      apt-get update && apt-get install -y --no-install-recommends "libc6-dev-$TARGETARCH-cross" "gcc-$target" \
      && rm -rf /var/lib/apt/lists/*; fi
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY scripts scripts
RUN scripts/fetch-rules.sh /crs && mkdir -p /out/crs && mv /crs/rules /crs/LICENSE /crs/VERSION /out/crs/
COPY internal internal
COPY plugins plugins
RUN case "$TARGETARCH" in amd64) cc=x86_64-linux-gnu-gcc;; arm64) cc=aarch64-linux-gnu-gcc;; *) exit 1;; esac; \
    GOOS=linux GOARCH=$TARGETARCH CC=$cc scripts/build-module.sh /out/modules

# The version in this line and in the ENGINE file belong together.
FROM envoyproxy/envoy:distroless-v1.40.2@sha256:09ca6f2140a61ad8df11779a4a30d52b48433d444466328494f9188c9c35eded AS envoy

FROM gcr.io/distroless/base-nossl-debian13:nonroot@sha256:a6d287ece9070d33e24682f426e24c95f3ee30ca5a5ffc0826d6be87aba0441b AS aio
COPY LICENSE THIRD_PARTY_NOTICES.txt /usr/share/doc/f12/
COPY --from=envoy /usr/local/bin/envoy /usr/local/bin/envoy
COPY --from=build /out/f12 /usr/local/lib/f12/f12
COPY --from=filter /out/modules /usr/local/lib/f12/modules
COPY --from=filter /out/crs /usr/local/share/f12/crs
COPY --from=build /out/f12-launcher /usr/local/bin/f12-launcher
# Under this name the launcher runs the active version: docker exec <container> f12 version
COPY --from=build /out/f12-launcher /usr/local/bin/f12
COPY --from=build --chown=65532:65532 /empty/data /data
COPY --from=build --chown=65532:65532 /empty/run /run/f12
USER 65532:65532
VOLUME /data
EXPOSE 8080 8443/tcp 8443/udp 8181 8182
STOPSIGNAL SIGTERM
HEALTHCHECK --interval=15s --timeout=5s --start-period=60s --retries=3 CMD ["/usr/local/bin/f12-launcher", "health"]
ENTRYPOINT ["/usr/local/bin/f12-launcher"]
CMD ["run"]

# The same files for a machine without containers, see deploy/lxc and scripts/release.sh.
FROM scratch AS package
COPY --from=envoy /usr/local/bin/envoy /bin/envoy
COPY --from=build /out/f12-launcher /bin/f12-launcher
COPY --from=build /out/f12-launcher /bin/f12
COPY --from=build /out/f12 /lib/f12
COPY --from=filter /out/modules /modules
COPY --from=filter /out/crs /crs
COPY deploy/lxc/install.sh deploy/lxc/harden.sh deploy/lxc/share.sh deploy/lxc/check-health deploy/lxc/f12 deploy/lxc/f12.service deploy/lxc/f12-ports.service deploy/lxc/f12-base.socket deploy/lxc/f12-base.service deploy/lxc/f12-base-nightly.service deploy/lxc/f12-base-nightly.timer deploy/lxc/ports.nft LICENSE THIRD_PARTY_NOTICES.txt /
COPY --from=build /out/VERSION /out/ENGINE /

# The same programs as aio; the mode decides which of them run.
FROM aio AS data-plane
# Docker gives a new shared volume the owner of this directory, whichever container starts first.
COPY --from=build --chown=65532:65532 /empty/join /join
ENV F12_MODE=data-plane

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5 AS control-plane
COPY LICENSE THIRD_PARTY_NOTICES.txt /usr/share/doc/f12/
COPY --from=build /out/f12 /usr/local/lib/f12/f12
# Settings are tried against the rules before they are published.
COPY --from=filter /out/crs /usr/local/share/f12/crs
COPY --from=build /out/f12-launcher /usr/local/bin/f12-launcher
COPY --from=build /out/f12-launcher /usr/local/bin/f12
COPY --from=build --chown=65532:65532 /empty/data /data
COPY --from=build --chown=65532:65532 /empty/run /run/f12
# Shared with the data-plane container on the same machine, see deploy/stack.
COPY --from=build --chown=65532:65532 /empty/join /join
ENV F12_MODE=control-plane
USER 65532:65532
VOLUME /data
EXPOSE 8181 8182
STOPSIGNAL SIGTERM
HEALTHCHECK --interval=15s --timeout=5s --start-period=60s --retries=3 CMD ["/usr/local/bin/f12-launcher", "health"]
ENTRYPOINT ["/usr/local/bin/f12-launcher"]
CMD ["run"]
