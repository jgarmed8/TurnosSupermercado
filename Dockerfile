FROM golang:alpine

RUN apk add --no-cache make && adduser -D tester

ENV GOCACHE=/tmp/go-cache \
    GOMODCACHE=/tmp/go-mod

USER tester

COPY --chown=tester go.mod Makefile /home/tester/
RUN make -C /home/tester install && \
    rm /home/tester/go.mod /home/tester/Makefile

WORKDIR /app/test

ENTRYPOINT ["make", "test"]
