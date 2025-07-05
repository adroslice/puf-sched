# puf-sched

A minimal Go application that schedules and executes HTTP requests to PufferPanel nodes using OAuth2 authentication and systemd-like calendar scheduling.

## Features

- **OAuth2 Authentication**: Secure authentication with PufferPanel using client credentials flow
- **Systemd Calendar Scheduling**: Uses systemd calendar event format for flexible scheduling
- **HTTP Request Execution**: Configurable HTTP requests with custom headers and timeouts
- **Minimal Logging**: Uses Go's structured logging (slog) for essential information
- **TOML Configuration**: Simple configuration file format

## Installation

```bash
go build -o puf-sched .
```

## Configuration

Create a `config.toml` file (see `config.toml.example` for reference):

```toml
[oauth2]
client_id = "your-client-id"
client_secret = "your-client-secret"
token_url = "https://your-pufferpanel.example.com/oauth2/token"
scopes = ["servers.view", "servers.edit"]

[[jobs]]
name = "restart-server-1"
schedule = "*-*-* 4:00"  # Daily at 4 AM
url = "https://your-pufferpanel.example.com/api/servers/server-1/restart"
method = "POST"
timeout = "2m"

[[jobs]]
name = "check-server-status"
schedule = "*:0/15"  # Every 15 minutes
url = "https://your-pufferpanel.example.com/api/servers/server-1/status"
method = "GET"
timeout = "30s"
```

## Schedule Format

Uses systemd calendar event format (not cron). Examples:

- `*-*-* 4:00` - Daily at 4 AM
- `*:0/15` - Every 15 minutes
- `Mon *-*-* 9:00` - Every Monday at 9 AM
- `Sun *-*-* 2:00` - Every Sunday at 2 AM

## Usage

```bash
./puf-sched -config config.toml
```

## Systemd Service

Install as a systemd service:

```bash
sudo cp puf-sched /opt/puf-sched/
sudo cp config.toml /etc/puf-sched/
sudo cp puf-sched.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable puf-sched
sudo systemctl start puf-sched
```

## Dependencies

- `github.com/BurntSushi/toml` - TOML configuration parsing
- `github.com/synthesio/zcalendar` - Systemd calendar event parsing
- `golang.org/x/oauth2` - OAuth2 client implementation

## License

MIT License