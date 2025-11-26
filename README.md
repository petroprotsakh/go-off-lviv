# ⚡ off-lviv

Go application for tracking electricity outage schedules in Lviv region, Ukraine.

> [!TIP]
> TL;DR: робилось чисто для інтеграції розкладу в [Home Assistant](https://www.home-assistant.io/) для деяких корисних автоматизацій дому.
> У кожного обленерго свої форми поширення даних, наш постить графіки в картинках і HTML :)
> Потрібен був доступний структурований графік, тому от.
> 
> Крутиться це діло тут: https://off.omko.online, поки вдома не сіли батарейки — працюватиме.
> 
> Нижче про селфхост.

## Quick Start

Most useful commands are also available in the Makefile.

```bash
# Clone or download the repository
cd go-off-lviv
```

### Standalone

#### Prerequisites

- Go 1.24.2 or later

```bash
go run .
```

Or

```bash
go build -o off-lviv
./off-lviv
```

The server will start on `http://localhost:8080` by default.
The port can be configured using the `OFF_PORT` environment variable:

```bash
OFF_PORT=3000 ./off-lviv
```

### Docker

Dockerfile is included.

```bash
docker build -t off-lviv:latest .
docker run --rm -p 8080:8080 off-lviv:latest
```

### Docker Compose

Rename `docker-compose-sample.yml` to `docker-compose.yml` and make the necessary adjustments.

```bash
docker-compose up --build -d
```

## Usage

### Web Interface

Visit `http://localhost:8080` in your browser to see:
- Current power outage schedules for selected group
- All available power groups (1.1, 1.2, 2.1, 2.2, etc.)
- Outage time ranges for each group
- Is the group currently powered on?
- Last schedule update as provided by upstream, last fetch from upstream timestamps

The page automatically refreshes every 5 minutes.

### JSON API

#### Get Schedule Data

```bash
GET /api/schedule
```

**Response Example:**

```json
{
  "groups": {
    "1.1": {
      "name": "1.1",
      "has_power": true,
      "next_outage_at": "2025-11-27T11:00:00+02:00",
      "days": {
        "26.11.2025": {
          "outages": [],
          "raw_message": "Група 1.1. Електроенергія є.",
          "last_updated": "2025-11-26T19:27:00+02:00"
        },
        "27.11.2025": {
          "outages": [
            {
              "from": "11:00",
              "to": "14:30"
            }
          ],
          "raw_message": "Група 1.1. Електроенергії немає з 11:00 до 14:30.",
          "last_updated": "2025-11-26T19:05:00+02:00"
        }
      }
    },
    "1.2": {
      "name": "1.2",
      "has_power": true,
      "next_outage_at": "2025-11-27T18:00:00+02:00",
      "days": {
        "26.11.2025": {
          "outages": [
            {
              "from": "14:00",
              "to": "17:30"
            }
          ],
          "raw_message": "Група 1.2. Електроенергії немає з 14:00 до 17:30.",
          "last_updated": "2025-11-26T19:27:00+02:00"
        },
        "27.11.2025": {
          "outages": [
            {
              "from": "18:00",
              "to": "20:00"
            }
          ],
          "raw_message": "Група 1.2. Електроенергії немає з 18:00 до 20:00.",
          "last_updated": "2025-11-26T19:05:00+02:00"
        }
      }
    }
  },
  "fetched_at": "2025-11-26T21:35:31.17706+02:00"
}
```

#### Health Check

```bash
GET /health
```

Returns server status and last update information.

#### Metrics

```bash
GET /metrics
```

Returns usage statistics including unique users, request counts, and uptime.

```bash
GET /metrics/requests
```

Returns recent request logs (last 100 requests with IP, timestamp, and user agent).

## Persistence and Configuration

The application does not persist any data. All data is fetched from the official website every time the server is started and lives in memory.
There are no configuration options except for the port number via the `OFF_PORT` environment variable.

## License

MIT License — feel free to use this for any purpose.
