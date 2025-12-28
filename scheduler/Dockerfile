FROM debian:bookworm AS sqlc-generate
RUN apt update
RUN apt install -y ca-certificates

COPY --from=kjconroy/sqlc /workspace/sqlc /usr/bin/sqlc
WORKDIR /intual
COPY . .

RUN /usr/bin/sqlc generate -f scheduler/sqlc.yml


FROM golang:1.24 AS builder

COPY --from=sqlc-generate /intual /build/intual
WORKDIR /build/intual/scheduler

# Ensure the schema files are copied to the correct location
COPY schema ./schema

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o intual-scheduler


FROM debian:bookworm AS runner
RUN apt update
RUN apt install -y ca-certificates

RUN apt install -y apt-transport-https curl gnupg && \
  curl -sLf --retry 3 --tlsv1.2 --proto "=https" 'https://packages.doppler.com/public/cli/gpg.DE2A7741A397C129.key' | gpg --dearmor -o /usr/share/keyrings/doppler-archive-keyring.gpg && \
  echo "deb [signed-by=/usr/share/keyrings/doppler-archive-keyring.gpg] https://packages.doppler.com/public/cli/deb/debian any-version main" | tee /etc/apt/sources.list.d/doppler-cli.list && \
  apt update && \
  apt -y install doppler

WORKDIR /runner

COPY --from=builder /build/intual/api/intual-scheduler intual-scheduler

EXPOSE 8080

ENTRYPOINT [ "doppler", "run", "--", "/runner/intual-scheduler" ]