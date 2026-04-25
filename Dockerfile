FROM golang:alpine AS build

WORKDIR /src
COPY ./src/ /src/
RUN go mod tidy
RUN go build .

FROM alpine

WORKDIR /app

RUN wget https://github.com/chatmail/core/releases/download/v2.49.0/deltachat-rpc-server-x86_64-linux
RUN mv deltachat-rpc-server-x86_64-linux /usr/bin/deltachat-rpc-server
RUN chmod 777 /usr/bin/deltachat-rpc-server

COPY --from=build /src/proxybot /app/
COPY ./setup.sh setup.sh

CMD [ "sh", "setup.sh" ]
