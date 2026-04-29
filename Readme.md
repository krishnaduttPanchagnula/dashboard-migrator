# Dashboard Migrator (dm)

A command-line tool written in Go that migrates AWS CloudWatch dashboards to Grafana. It converts CloudWatch's JSON dashboard format into Grafana-compatible JSON, handling metric arrays, dot/ellipsis inheritance, math expressions, and all widget types.

![Migrated dashboard in Grafana](docs/grafana-dashboard.png)

## Supported Widget & Panel Types

| CloudWatch Widget | CloudWatch View | Grafana Panel Type |
|---|---|---|
| `metric` | `timeSeries` | `timeseries` |
| `metric` | `singleValue` | `stat` |
| `metric` | `gauge` | `gauge` |
| `metric` | `pie` | `piechart` |
| `metric` | `bar` | `barchart` |
| `metric` | `table` | `table` |
| `text` | - | `text` (markdown preserved) |
| `log` | - | `logs` (query + region preserved) |
| `alarm` | - | `alertlist` (alarm ARNs preserved) |

Additional features converted:
- **Metric math expressions** (`SEARCH()`, arithmetic, etc.)
- **Single-dot (`.`) inheritance** between metric rows
- **Ellipsis (`...`) inheritance** for repeated metrics with different stats/dimensions
- **Stacked charts** mapped to Grafana stacking config
- **Per-metric overrides** (stat, region, label, period, visibility)
- **Datasource templating** variable for runtime datasource selection
- **`__inputs` / `__requires`** sections for Grafana import compatibility

## Installation

### Homebrew (macOS & Linux)

```bash
brew install krishnaduttPanchagnula/dashboard-migrator/dm
```

### Pre-compiled Binaries

Download from the [Releases](https://github.com/krishnaduttPanchagnula/dashboard-migrator/releases) page. Binaries are available for Linux, macOS, and Windows (`amd64`, `arm64`, `386`).

### Build from Source

Requires Go 1.20+.

```bash
git clone https://github.com/krishnaduttPanchagnula/dashboard-migrator.git
cd dashboard-migrator
go build -o dm .
sudo mv dm /usr/local/bin/
```

## Usage

### 1. Migrate directly from AWS

Fetches dashboards from your AWS account and presents an interactive multi-select list.

```bash
dm migrate --from aws --to grafana --region us-east-1
```

Output is saved to `./grafana/<dashboard-name>.json`.

Requires standard AWS credentials (`AWS_PROFILE`, `AWS_REGION`, environment variables, or instance profile).

### 2. Migrate a single file

```bash
dm migrate --from-file ./my-cloudwatch-dashboard.json
```

Default output: `./grafana-my-cloudwatch-dashboard.json`

Specify output path:

```bash
dm migrate --from-file ./my-cw-dash.json --output ./grafana-dash.json
```

### 3. Migrate an entire folder

Converts all `.json` files in the folder concurrently.

```bash
dm migrate --from-folder ./cloudwatch-dashboards/
```

Default output: `./grafana-cloudwatch-dashboards/`

Specify output directory:

```bash
dm migrate --from-folder ./cloudwatch-dashboards/ --output ./grafana_dashboards/
```

### 4. Custom datasource UID

Override the default datasource UID used in generated panels:

```bash
dm migrate --from-file ./dash.json --datasource-uid my-cloudwatch-ds
```

### All flags

```
dm migrate [flags]

Flags:
      --from string            Source (e.g., aws)
      --to string              Destination (e.g., grafana)
      --region string          AWS Region
      --from-file string       Path to source dashboard file
      --from-folder string     Path to source dashboard folder
      --output string          Path to output file or folder
      --datasource-uid string  Grafana CloudWatch datasource UID (default: $datasource template var)
```

## Testing with Grafana (Docker)

A `docker-compose.yaml` is included to spin up a local Grafana instance with provisioned dashboards for testing.

```bash
# 1. Migrate the sample dashboards
dm migrate --from-folder ./cloudwatch-dashboards/ --output ./grafana_dashboards/

# 2. Start Grafana
docker compose up -d

# 3. Open Grafana
open http://localhost:3000
# Default credentials: admin / admin
```

The migrated dashboards appear under the **CloudWatch Migrated** folder.

![CloudWatch Migrated folder in Grafana](docs/grafana-dashboard-list.png)

To stop Grafana:

```bash
docker compose down
```

## Sample Dashboards

The `cloudwatch-dashboards/` directory contains sample CloudWatch dashboards for testing:

| File | Description |
|---|---|
| `comprehensive-cw.json` | All widget types: timeSeries, singleValue, gauge, pie, bar, table, text, log, alarm, stacked, math expressions, ellipsis inheritance |
| `ec2-cw.json` | EC2 metrics with dot inheritance |
| `ecs-cw.json` | ECS CPU and memory |
| `eks-cw.json` | EKS ContainerInsights |
| `lambda-cw.json` | Lambda invocations, errors, duration |
| `rds-cw.json` | RDS CPU and connections |

## How It Works

1. **Parse** the CloudWatch dashboard JSON, extracting widgets and their properties
2. **Convert** each widget to the corresponding Grafana panel type
3. **Transform** CloudWatch metric arrays (with `.` and `...` shorthand) into explicit Grafana targets with namespace, metric name, dimensions, stat, and period
4. **Map** math expressions to Grafana expression targets
5. **Generate** a complete Grafana dashboard JSON with templating variables, `__inputs`, `__requires`, and proper schema version

## Limitations

- **Visual styling**: CloudWatch-specific colors are stripped; Grafana applies its own theme
- **Custom widgets**: Non-standard CloudWatch widget types fall back to a generic `graph` panel
- **Alarm panel**: Alarm ARNs are stored as tags but not directly wired to Grafana alerting rules (requires manual setup)
- **Log queries**: CloudWatch Logs Insights queries are preserved but require a working CloudWatch datasource in Grafana to execute
