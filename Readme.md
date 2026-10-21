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
| `log` | `table` / `pie` / `bar` / `gauge` / `singleValue` / `timeSeries` | `table` / `piechart` / `barchart` / `gauge` / `stat` / `timeseries` |
| `alarm` | - | `alertlist` + CloudWatch annotation query |

Additional features converted:
- **Metric math expressions** (`SEARCH()`, arithmetic, etc.) — expressions run in the
  code editor mode of the datasource, the metrics they reference keep their CloudWatch id
- **Single-dot (`.`) inheritance** between metric rows
- **Ellipsis (`...`) inheritance** — the elements after `...` overwrite the tail of the
  previous row, exactly like the CloudWatch console writes them
- **Stacked charts** mapped to Grafana stacking config
- **Per-metric overrides** (stat, region, label, period, visibility, axis)
- **Left/right axis** min/max mapped to the Grafana field config
- **Alarm annotations** of a metric widget mapped to CloudWatch annotation queries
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

Grafana picks up changed dashboards from disk. If you delete the output folder while Grafana
runs, restart Grafana so it watches the new folder.

To stop Grafana:

```bash
docker compose down
```

## Community Dashboards Used For Testing

`cloudwatch-dashboards/` contains real dashboards published by the community. They are the
input of the test suite and cover every widget and view type of CloudWatch:

| File | Source | Covers |
|---|---|---|
| `network-firewall.json` | [aws-samples/aws-networkfirewall-cfn-templates](https://github.com/aws-samples/aws-networkfirewall-cfn-templates) | 60 widgets, text/metric/log, math expressions, gauge, pie, table, singleValue |
| `cloudtrail-vpc.json` | [aws-samples/aws-management-and-governance-samples](https://github.com/aws-samples/aws-management-and-governance-samples) | 43 widgets, 33 log widgets with table/pie/bar/timeSeries views |
| `iceberg-metadata.json` | [aws-samples/monitoring-apache-iceberg-table-metadata-layer](https://github.com/aws-samples/monitoring-apache-iceberg-table-metadata-layer) | `...` inheritance over 48 partitions, pie, bar, table |
| `containerinsights-appmesh.json` | [aws-samples/amazon-cloudwatch-container-insights](https://github.com/aws-samples/amazon-cloudwatch-container-insights) | Container Insights metrics, text and log widgets |
| `confluent-kafka.json` | [confluentinc/jmx-monitoring-stacks](https://github.com/confluentinc/jmx-monitoring-stacks) | 18 widgets, gauge and singleValue |
| `mwaa-serverless.json` | [aws-samples/amazon-mwaa-examples](https://github.com/aws-samples/amazon-mwaa-examples) | `SEARCH()` math expressions, pie and bar |
| `agones-eks.json` | [aws-samples/multi-cluster-allocation-demo-for-agones-on-eks](https://github.com/aws-samples/multi-cluster-allocation-demo-for-agones-on-eks) | `...` inheritance over three dimensions, right axis |
| `eks-vpc-cni.json` | [aws-samples/fleet-management-on-amazon-eks-workshop](https://github.com/aws-samples/fleet-management-on-amazon-eks-workshop) | gauge with math expressions |
| `ecr-watch-logs.json` | [porscheofficial/terraform-aws-ecr-watch](https://github.com/porscheofficial/terraform-aws-ecr-watch) | log widgets with pie and table views |
| `comprehensive-cw.json` | written for this project | alarm widget, log widget without view, ellipsis and dot inheritance |

The migrated result of every file is committed in `grafana_dashboards/`. A test keeps both
folders in sync, so `go test ./...` fails when a dashboard is regenerated but not copied.

## How It Works

1. **Parse** the CloudWatch dashboard JSON, extracting widgets and their properties
2. **Convert** each widget to the corresponding Grafana panel type
3. **Transform** CloudWatch metric arrays (with `.` and `...` shorthand) into explicit Grafana targets with namespace, metric name, dimensions, stat, and period
4. **Map** math expressions to Grafana expression targets (code editor mode, so the datasource runs them as math)
5. **Generate** a complete Grafana dashboard JSON with templating variables, `__inputs`, `__requires`, and proper schema version

## Verification

The generated dashboards were checked against a real Grafana **13.2.4** instance with the
bundled **CloudWatch datasource**:

- every migrated dashboard loads without a provisioning error
- every one of the 338 generated queries passes the validation of the CloudWatch datasource
  (namespace, metric name, statistic, metric id, expression mode) and only fails on the AWS
  credentials, which are not needed to convert a dashboard
- the panel types, options, field configs and transformations of every CloudWatch view are
  covered by `go test ./...`

`internal/migrator/schema_test.go` mirrors the query model of the CloudWatch datasource
(`grafana/grafana-cloudwatch-datasource`), so a wrong field name in a generated target fails
the test suite.

## Limitations

- **AWS credentials**: the conversion needs no credentials, but the dashboards only show data
  when the Grafana CloudWatch datasource has credentials for the account of the dashboard
- **Visual styling**: CloudWatch-specific colors are stripped; Grafana applies its own theme
- **Custom widgets**: non-standard CloudWatch widget types fall back to a `timeseries` panel
- **Alarm widget**: CloudWatch alarms have no list panel in Grafana. The alarm ARNs are kept in
  the panel (`alertlist` + description) and every alarm is added as a CloudWatch annotation
  query, so the alarm state changes show up on the charts. The alert list itself stays empty
  because Grafana only lists its own alert rules
- **Table view**: CloudWatch shows one row per resource, Grafana reduces every series to its
  last value and shows one column per series. The data is the same, the orientation is not
- **Log queries**: CloudWatch Logs Insights queries are preserved but require a working
  CloudWatch datasource in Grafana to execute
