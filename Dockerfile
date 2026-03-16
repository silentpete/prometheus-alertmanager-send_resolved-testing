FROM golang as builder
WORKDIR /go/src/webhook
COPY "$PWD"/webhook.go .
RUN env GOOS=linux GOARCH=386 go build -v

FROM scratch
COPY --from=builder /go/src/webhook/webhook /bin/webhook
EXPOSE 4567
ENTRYPOINT [ "/bin/webhook" ]
