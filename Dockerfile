# ---------- D-Modem builder ----------
FROM alpine:latest AS dmodem-builder

# libre (the SIP user agent) and Mbed TLS are cloned and built by CMake.
RUN apk add --no-cache \
        build-base clang cmake samurai git pkgconf linux-headers

WORKDIR /build
RUN git clone --depth=1 https://github.com/D-Modem/D-Modem.git . \
    && cmake -B build -G Ninja \
        -DCMAKE_BUILD_TYPE=Release \
        -DCMAKE_INSTALL_PREFIX=/usr \
        -DDMODEM_TESTS=OFF \
        -DDMODEM_APP_DMODEM=OFF \
    && cmake --build build --target dmodemd -j"$(nproc)" \
    && mkdir -p /out \
    && cp build/dmodemd/dmodemd /out/

# ---------- agetty builder ----------
FROM alpine:latest AS agetty-builder

RUN apk add --no-cache git build-base meson ninja python3 musl-dev bison flex pkgconf linux-headers
WORKDIR /build
ARG UTIL_LINUX_REF=v2.42.4
RUN git clone --depth=1 --branch "${UTIL_LINUX_REF}" https://github.com/util-linux/util-linux.git .

# Alpine 3.25's musl does not define the utmp/wtmp path macros in
# <paths.h> that util-linux's agetty references. Provide the conventional
# no-op paths so agetty builds without changing its behavior.
RUN printf '\n#ifndef _PATH_UTMP\n#define _PATH_UTMP "/dev/null/utmp"\n#endif\n#ifndef _PATH_WTMP\n#define _PATH_WTMP "/dev/null/wtmp"\n#endif\n' >> include/pathnames.h

RUN LDFLAGS="-static" meson setup build \
        --default-library=static \
        -Db_pie=false \
        -Dbuild-agetty=enabled \
        -Dauto_features=disabled \
    && ninja -C build agetty

RUN mkdir -p /out \
    && cp "$(find build -type f -name agetty | head -1)" /out/agetty

# ---------- dialup launcher builder ----------
FROM golang:alpine AS dialup-builder

WORKDIR /build
COPY dialup/go.mod dialup/go.sum ./
COPY dialup/*.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/dialup

# ---------- D-Modem/login builder ----------
FROM golang:alpine AS login-builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build
RUN git clone --depth=1 https://github.com/D-Modem/login.git . \
    && CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" \
        -o /out/dmodem-login ./cmd/dmodem-login

# ---------- runtime ----------
FROM alpine:latest

# dmodemd links libstdc++ and libgcc; libre and Mbed TLS are static.
RUN apk add --no-cache libstdc++ libgcc \
    && mkdir -p /var/lib/dmodem /var/lib/dmodem-login

COPY --from=dmodem-builder    /out/dmodemd     /usr/local/bin/dmodemd
COPY --from=agetty-builder    /out/agetty      /usr/local/bin/agetty
COPY --from=dialup-builder    /out/dialup      /usr/local/bin/dialup
COPY --from=login-builder     /out/dmodem-login /usr/local/bin/dmodem-login

COPY container/dn42.crt container/group container/issue.dial container/passwd /etc/
COPY container/asterisk/ /etc/asterisk/
COPY container/tel42dialup/ /etc/tel42dialup/
RUN chmod 600 /etc/asterisk/dmodem-login.users \
    && chmod 640 /etc/asterisk/dmodem-login.conf

ENTRYPOINT ["/usr/local/bin/dialup", "supervisor"]
