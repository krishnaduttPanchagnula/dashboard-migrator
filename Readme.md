# Dashboard Migrator (dm)

`dm` (Dashboard Migrator) is a powerful, interactive command-line tool written in Go, specifically designed to bridge the gap between AWS CloudWatch and Grafana. It allows users to quickly convert CloudWatch dashboard formats into Grafana JSON dashboard definitions.

## What does this tool do?

Translating AWS CloudWatch JSON format to Grafana's complex JSON dashboard definitions can be tedious and error-prone. This tool parses the complex structure of CloudWatch metric representations—including array inheritance, statistics, dimensional mappings, and implicit logic—and translates them accurately into Grafana `timeseries` target definitions. 

It operates in three primary modes:

1. **Direct AWS Migration (`--from aws --to grafana`)**: 
   Fetches all custom dashboards directly from your AWS account using standard AWS configuration profiles. It presents an interactive, multi-select list (powered by Bubble Tea) where you can choose which dashboards you wish to migrate. The selected dashboards are seamlessly translated and saved locally into a `grafana` directory.
   
2. **Single File Migration (`--from-file`)**:
   Locally convert an existing AWS CloudWatch JSON file into a Grafana dashboard file.
   
3. **Bulk Folder Migration (`--from-folder`)**:
   Recursively reads a local directory for CloudWatch JSON dashboard files, performing parallel, race-condition-safe conversions on all files and outputting them into a target directory.

## Installation

### Using Homebrew (macOS & Linux)
You can easily install `dm` using Homebrew directly from this repository:

```bash
brew install krishnaduttPanchagnula/dashboard-migrator/dm
```

### Using Pre-compiled Binaries
The easiest way to install `dm` is by downloading a pre-compiled binary from the [Releases](https://github.com/krishnaduttPanchagnula/dashboard-migrator/releases) page. We provide binaries for Linux, macOS (Darwin), and Windows across multiple architectures (`amd64`, `arm64`, and `386`).

Extract the archive and move the `dm` executable to a directory in your `$PATH`.

### Build from Source
If you have Go installed (1.20+), you can build it from source:
```bash
git clone https://github.com/krishnaduttPanchagnula/dashboard-migrator.git
cd dashboard-migrator
go build -o dm .
sudo mv dm /usr/local/bin/
```

## How to Use

### 1. Direct from AWS
*Make sure your standard AWS environment variables (`AWS_PROFILE`, `AWS_REGION`, etc.) are configured or you are running this on a machine with configured AWS credentials.*

```bash
# Will present an interactive list of your AWS CloudWatch Dashboards
dm migrate --from aws --to grafana --region us-east-1
```
*Dashboards are saved into the `./grafana/<dashboard-name>.json` folder.*

### 2. Single File Migration
Convert a local CloudWatch dashboard JSON file:

```bash
dm migrate --from-file ./cloudwatch-dash.json
```
*If `--output` is not specified, it will default to `./grafana-cloudwatch-dash.json`.*

To specify an output explicitly:
```bash
dm migrate --from-file ./cloudwatch-dash.json --output ./my-grafana-dash.json
```

### 3. Bulk Folder Migration
Convert an entire directory containing multiple CloudWatch dashboard JSON files concurrently:

```bash
dm migrate --from-folder ./aws_exports/
```
*If `--output` is not specified, it defaults to a folder named `grafana-aws_exports`.*

To specify an output directory explicitly:
```bash
dm migrate --from-folder ./aws_exports/ --output ./grafana_ready/
```

## Limitations

Currently, the `dm` tool provides robust conversion but has a few known limitations:
- **Panel Support**: It heavily focuses on converting standard CloudWatch `metric` panels into Grafana `timeseries` panels, and `text` panels into Grafana `text` panels. Other more esoteric CloudWatch widget types (like custom widgets, alarm widgets, or log tables) may fall back to generic "graph" skeletons that require manual Grafana tweaking.
- **Metric Math**: Complex CloudWatch Metric Math formulas (e.g., using `SEARCH()` expressions or dynamic math strings mapped as expressions rather than standard dimensional arrays) might not convert perfectly and will need manual validation in Grafana.
- **Visual Styling**: Fine-grained visual formatting explicitly defined in CloudWatch (like strict custom hexadecimal colors mapped to specific dimensions) are intentionally stripped to allow Grafana's thematic engines to manage the aesthetic.
- **Dashboard Schema**: The tool exports to Grafana Schema Version 16. If you are importing into a very old Grafana instance, you may encounter strict typing errors. 
