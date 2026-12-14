FROM golang:1.27 AS builder
WORKDIR /go/src/github.com/moov-io/fed
RUN apt-get update && apt-get install -y make gcc g++
COPY . .
ARG VERSION=dev
RUN make build VERSION=${VERSION}
RUN useradd --shell /bin/false moov

FROM scratch
LABEL maintainer="Moov <oss@moov.io>"

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /go/src/github.com/moov-io/fed/bin/server /bin/server
COPY --from=builder /etc/passwd /etc/passwd

COPY data/*.txt /data/fed/

ENV FEDACH_DATA_PATH=/data/fed/FedACHdir.txt
ENV FEDWIRE_DATA_PATH=/data/fed/fpddir.txt

USER moov
EXPOSE 8086
EXPOSE 9096
ENTRYPOINT ["/bin/server"]
