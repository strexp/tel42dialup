# ---------- d-modem builder ----------
FROM debian:latest AS dmodem-builder

ARG DEBIAN_FRONTEND=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends \
        git build-essential gcc-multilib pkg-config ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /build
RUN git clone http://github.com/YukariChiba/d-modem -b static . \
    && git submodule init && git submodule update
RUN make NO_PULSE=1 -j"$(nproc)"

RUN mkdir -p /out \
    && cp d-modem slmodemd/slmodemd /out/

# ---------- agetty builder ----------
FROM alpine:latest AS agetty-builder

RUN apk add --no-cache git build-base meson ninja python3 musl-dev bison flex pkgconf linux-headers
WORKDIR /build
RUN git clone --depth=1 https://github.com/util-linux/util-linux .

RUN LDFLAGS="-static" meson setup build \
        --default-library=static \
        -Db_pie=false \
        -Dbuild-agetty=enabled \
        -Dauto_features=disabled \
    && ninja -C build agetty

RUN mkdir -p /out \
    && cp "$(find build -type f -name agetty | head -1)" /out/agetty

# ---------- go supervisord builder ----------
FROM golang:alpine AS supervisor-builder

RUN apk add --no-cache git
WORKDIR /build
RUN git clone --depth=1 https://github.com/ochinchina/supervisord .
RUN CGO_ENABLED=0 GOOS=linux go build -tags release -a -ldflags="-s -w" -o /out/supervisord

# ---------- menu builder ----------
FROM golang:alpine AS menu-builder

WORKDIR /build
COPY menu/go.mod ./
COPY menu/*.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/dialup

# ---------- runtime ----------
FROM scratch

COPY --from=dmodem-builder    /out/d-modem      /usr/local/bin/d-modem
COPY --from=dmodem-builder    /out/slmodemd     /usr/local/bin/slmodemd
COPY --from=agetty-builder    /out/agetty       /usr/local/bin/agetty
COPY --from=supervisor-builder /out/supervisord /usr/local/bin/supervisord
COPY --from=menu-builder      /out/dialup       /usr/local/bin/dialup

COPY container/* /etc/

ENV MODEM_INIT_STRING=ATE0\12AT+MS=103,1\12ATA\12

ENTRYPOINT ["/usr/local/bin/supervisord", "-c", "/etc/supervisord.conf"]
