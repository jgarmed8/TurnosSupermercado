FROM golang:alpine

RUN apk add --no-cache make && adduser -D tester

ENV GOCACHE=/tmp/go-cache \
    GOMODCACHE=/tmp/go-mod

USER tester

COPY --chown=tester go.mod Makefile /home/tester/
RUN cd /home/tester && make install

WORKDIR /app/test

ENTRYPOINT ["make", "test"]
