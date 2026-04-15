# MPI Community Ring Detector

## Project Overview

**mpi-community-ring-detector** is a system for detecting suspicious "patient identity ring" communities in Hospital Information Systems (HIS). By constructing a "Patient-Visit Event" bipartite graph and applying the Louvain community detection algorithm, it identifies suspicious patient groups that "should be independent but are linked together through high-risk behaviors", quantifies the scope of affected medical records/billing records, and provides investigation evidence for the IT department and medical insurance office.

## Core Problem

In large hospitals, the following situations occasionally occur:
- Multiple visit cards bound to the same ID card (shared visit card)
- Different names appearing under the same ID card (identity fraud)
- Multiple patients with highly overlapping home addresses (suspected same person)

These "ring" behaviors lead to:
- Medical record confusion, affecting clinical safety
- Abnormalities in medical insurance settlement, triggering inspection risks
- Patient identity consistency verification failure

## Features

### Core Detection
- **Louvain Community Detection**: Automatically discovers highly cohesive patient communities
- **Anomalous Edge Detection**: Identifies suspicious patterns such as shared visit cards, same ID card with different names, and high address overlap
- **Blast Radius Quantification**: Calculates the impact scope of each suspicious community (number of medical records involved, billing amounts, etc.)

### Multi-Platform Support
- **Golang Graph Engine**: High-performance community detection and anomaly scoring
- **Python CLI**: Data adapter layer + command-line tool, supports scripted batch detection
- **TypeScript CLI**: Cross-platform command-line tool
- **Web Visualization**: D3.js force-directed graph + Dashboard

### Data Processing
- Supports CSV/JSON/Excel (.xlsx) format for patient master index and visit records
- Field name mapping configuration, adapts to different HIS system export formats
- Automatically adapts to multiple HIS data export formats
- Generates investigation reports meeting regulatory requirements

## Technical Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│ Python CLI  │────▶│ Golang API  │────▶│ TypeScript  │
│ (Data Adapt)│     │ (Graph Eng) │     │ CLI / Web   │
└─────────────┘     └─────────────┘     └─────────────┘
                            │
                            ▼
                    ┌─────────────┐
                    │ D3.js Viz   │
                    │ Dashboard   │
                    └─────────────┘
```

### Technology Stack

| Component | Technology |
|-----------|------------|
| Graph Engine | Golang + gonum/graph |
| Community Detection | Louvain Algorithm |
| Data Adapter | Python 3 + pandas + openpyxl |
| CLI | Click (Python) + Commander.js (TS) |
| Web Service | Express + TypeScript |
| Visualization | D3.js + ECharts |
| Field Mapping | YAML Configuration File |

## Quick Start

### Requirements

- Go 1.21+
- Python 3.9+
- Node.js 18+

### Installation

```bash
# Clone the project
git clone <repository-url>
cd mpi-community-ring-detector

# Install Python dependencies (including openpyxl for Excel support)
pip install -r requirements.txt

# Install Node.js dependencies
cd src/web && npm install

# Build Golang engine
cd src/go && go build -o mpi-ring-detect ./cmd/detect
```

### Usage Examples

```bash
# 1. Generate simulated data
python -m src.data.patient_generator --output data/samples/

# 2. Run detection
mpi-ring detect --patients data/samples/patients.csv --visits data/samples/visits.csv --output output/

# 3. View report
mpi-ring report --input output/detection_results.json

# 4. Start Web visualization
cd src/web && npm run start
```

## Project Structure

```
mpi-community-ring-detector/
├── src/
│   ├── data/           # Python data layer (patient generator, adapter)
│   ├── go/             # Golang graph engine (community detection, anomaly scoring)
│   │   ├── graph/      # Graph construction and serialization
│   │   ├── community/  # Louvain community detection
│   │   ├── detection/  # Anomaly detection and Blast Radius
│   │   ├── api/        # HTTP API server
│   │   └── cmd/detect/ # Standalone detection CLI entry
│   ├── cli/            # Python CLI tool
│   └── web/            # TypeScript/Web visualization
├── data/
│   └── samples/        # Sample datasets
├── README.md
└── requirements.txt
```

## Configuration

Detection parameters can be configured via `config.yaml`:

```yaml
detection:
  anomaly_threshold: 10.0    # Anomaly score threshold
  louvain_resolution: 1.0   # Louvain resolution parameter

blast_radius:
  visit_weight: 10
  dept_weight: 5
  address_weight: 3
```

## Output Example

```
=== Patient Identity Ring Detection Report ===
Detection Time: 2024-01-15 14:30:00
Data Scale: 500 patients, 2340 visit records

Suspicious Community Ranking:
#1  Score: 87.5  Patients: 4  Suspicious Edges: 6  Impact: 23 visits  Pattern: Shared Visit Card
#2  Score: 65.0  Patients: 3  Suspicious Edges: 4  Impact: 15 visits  Pattern: Same ID Different Name
#3  Score: 42.0  Patients: 2  Suspicious Edges: 2  Impact: 8 visits   Pattern: High Address Overlap

Recommended Investigation Priority:
1. Community #1 (Patients P0042, P0058, P0103, P0156) - Shared visit card risk highest
2. Community #2 (Patients P0078, P0089, P0120) - Same ID different name
3. Community #3 (Patients P0021, P0034) - High address overlap
```

## Use Cases

- **IT Department**: Daily patient identity consistency investigation in HIS operations
- **Medical Insurance Office**: Settlement anomaly tracing, pre-inspection self-check
- **Medical Affairs Department**: Patient identity recognition in medical quality control
- **Hospital Accreditation**: Data consistency compliance preparation

## CLI Usage

This project provides two CLI tools: Python CLI and TypeScript CLI, with identical functionality.

### Global Commands

```bash
# Python CLI
mpi-ring <command>

# TypeScript CLI
mpi-ring-ts <command>
```

### detect — Run Detection

Detects patient identity ring communities, outputs suspicious community list and anomaly scores.

```bash
mpi-ring detect --patients <patient data file> --visits <visit data file> --output <output directory>
```

**Main Parameters:**

| Parameter | Description | Default |
|-----------|-------------|---------|
| `--patients FILE` | Patient master index data file (CSV/JSON) | Required |
| `--visits FILE` | Visit record data file (CSV/JSON) | Required |
| `--output DIR` | Detection results output directory | `output/` |
| `--threshold SCORE` | Anomaly score threshold, communities below this value are filtered | `10.0` |
| `--engine-url URL` | Golang graph engine API address | `http://localhost:8080` |
| `--config FILE` | Custom configuration file (YAML) | `config.yaml` |
| `--format FORMAT` | Output format: `json`, `csv`, `table` | `json` |
| `--verbose` | Show detailed logs | false |

**Data Field Description:**

- `patients` file must contain: `patient_id`, `name`, `id_card`, `visit_card`, `address`
- `visits` file must contain: `visit_id`, `patient_id`, `visit_date`, `dept`

**Examples:**

```bash
# Basic detection (using sample data)
mpi-ring detect --patients data/samples/demo_suspicious.csv --visits data/samples/demo_visits.csv --output output/

# High sensitivity detection (lower threshold, detects more suspicious communities)
mpi-ring detect --patients data/samples/demo_suspicious.csv --visits data/samples/demo_visits.csv --output output/ --threshold 5.0

# Connect to remote engine
mpi-ring detect --patients data/samples/demo_suspicious.csv --visits data/samples/demo_visits.csv --output output/ --engine-url http://192.168.1.100:8080
```

### report — Generate Report

Generates colored report based on existing detection results.

```bash
mpi-ring report --input <detection result file>
```

**Main Parameters:**

| Parameter | Description | Default |
|-----------|-------------|---------|
| `--input FILE` | Detection result JSON file | Required |
| `--limit N` | Maximum number of suspicious communities to display | `10` |
| `--output FILE` | Output to file (default outputs to terminal) | - |
| `--format FORMAT` | Output format: `color` (colored), `plain` (plain text) | `color` |

**Examples:**

```bash
# View report in terminal
mpi-ring report --input output/detection_results.json

# Limit to first 5 suspicious communities
mpi-ring report --input output/detection_results.json --limit 5

# Export plain text report
mpi-ring report --input output/detection_results.json --format plain --output report.txt
```

### export — Export Data

Exports detection results in specified format.

```bash
mpi-ring export --input <detection result file> --output <output file> --format <format>
```

**Main Parameters:**

| Parameter | Description | Default |
|-----------|-------------|---------|
| `--input FILE` | Detection result JSON file | Required |
| `--output FILE` | Export target file path | Required |
| `--format FORMAT` | Export format: `json`, `csv`, `excel` | `json` |

**Examples:**

```bash
# Export to CSV (for analysis in Excel)
mpi-ring export --input output/detection_results.json --output suspicious_communities.csv --format csv

# Export to JSON
mpi-ring export --input output/detection_results.json --output result.json --format json
```

### status — Check Engine Status

Check the running status of the Golang graph engine.

```bash
mpi-ring status
```

**Example Output:**

```
Engine Status: Running
Engine Version: 1.0.0
API Address: http://localhost:8080
Last Detection: 2024-01-15 14:30:00
```

## Usage Examples

### Example 1: Normal Detection Flow

```bash
# Step 1: Ensure engine is running (auto-started if not)
python start.py

# Step 2: Run detection
mpi-ring detect --patients data/samples/demo_suspicious.csv --visits data/samples/demo_visits.csv --output output/

# Step 3: View report
mpi-ring report --input output/detection_results.json

# Step 4: Export results
mpi-ring export --input output/detection_results.json --output report.csv --format csv
```

### Example 2: Batch Detection

```bash
# Assuming multiple time periods of data
for date in 20240101 20240102 20240103; do
  mpi-ring detect \
    --patients data/patients_${date}.csv \
    --visits data/visits_${date}.csv \
    --output output/${date}/ \
    --threshold 8.0
done

# Summarize all reports
mpi-ring report --input output/20240101/detection_results.json --limit 20 > daily_reports.txt
```

### Example 3: Custom Threshold and Configuration

```bash
# Use custom configuration file
cat > my_config.yaml << 'EOF'
detection:
  anomaly_threshold: 15.0
  louvain_resolution: 0.8

blast_radius:
  visit_weight: 10
  dept_weight: 5
  address_weight: 3
EOF

# Run detection with custom configuration
mpi-ring detect \
  --patients data/samples/demo_suspicious.csv \
  --visits data/samples/demo_visits.csv \
  --output output/high_threshold/ \
  --config my_config.yaml \
  --verbose
```

## Web Visualization Guide

This project provides two Web visualization interfaces: **Dashboard** and **Graph View**.

### Startup Methods

**Method 1: Using start.py (Recommended)**

```bash
# Run in project root directory
python start.py
```

`start.py` will automatically detect and start the Golang graph engine and Web service.

**Method 2: Using Docker**

```bash
# Start all services
docker-compose up

# Or start in background mode
docker-compose up -d
```

**Method 3: Manual Startup**

```bash
# Terminal 1: Start Golang engine
cd src/go && go run ./cmd/detect/main.go

# Terminal 2: Start Node.js Web service
cd src/web && npm run start
```

### Access Addresses

| Service | Address |
|---------|---------|
| Dashboard | http://localhost:3000 |
| Graph View | http://localhost:3000/index.html |
| API | http://localhost:3000/api/* |

### Dashboard

The Dashboard displays a summary view of detection results, suitable for quickly understanding the overall situation.

**Features:**

| Feature | Description |
|---------|-------------|
| Statistics Cards | Display total patients, total visits, detected communities, anomalous communities, total suspicious edges |
| Impact Scope Bar Chart | Show each community's impact scope by patient count or visit count |
| Anomaly Pattern Distribution | Pie chart showing distribution of shared visit cards, same ID, high-risk addresses, etc. |
| Suspicious Community Ranking | Searchable, sortable community list with scores, patient count, visit count, anomaly patterns |
| Time Range Filter | Filter data by All/7 days/30 days/90 days |
| Dark Mode Toggle | Click the ◐ button at the top to toggle light/dark theme |
| View Details | Click "View Details" button on a community row to jump to graph view with that community automatically selected |

**Operation Examples:**

```bash
# 1. After starting the service, open browser
open http://localhost:3000

# 2. Wait for data to load, check statistics cards to understand overall situation

# 3. Search for specific communities in the "Suspicious Community Ranking" table
#    For example, search "shared visit card" to filter related communities

# 4. Click "View Details" to jump to graph view to see the detailed network structure of that community
```

### Graph View

The Graph View displays a force-directed graph of patient-visit events, suitable for in-depth analysis of suspicious community network structures.

**Features:**

| Feature | Description |
|---------|-------------|
| Node Filtering | Sidebar can toggle display/hide of patient nodes, visit nodes, suspicious edges |
| Suspicious Community List | Sidebar shows all detected suspicious communities, click to select |
| Node Hover | Mouse hover on node displays detailed patient or visit record information |
| Drag Nodes | Drag nodes to adjust layout |
| Zoom | Use +/- buttons or mouse wheel to zoom view |
| Reset View | Click ⊙ button to restore default view |
| Fullscreen Mode | Click ⛶ button to enter fullscreen |
| Legend | Bottom right shows node and edge color meanings |

**Node and Edge Legend:**

| Element | Color | Description |
|---------|-------|-------------|
| Patient Node | Blue dot | Represents patient identity |
| Visit Node | Green dot | Represents a visit record |
| Shared Visit Card Edge | Red line | Two patients share the same visit card |
| Same ID Card Edge | Orange line | Two patients use the same ID card |
| High-Risk Address Edge | Yellow line | Two patients have highly overlapping home addresses |

**Operation Examples:**

```bash
# 1. Open graph visualization page
open http://localhost:3000/index.html

# 2. Check legend in bottom right corner to understand color meanings

# 3. From the "Suspicious Communities" list in sidebar, click on a community
#    The graph view will highlight that community's network structure

# 4. Hover mouse over patient node to view patient detailed information
#    (ID card number, visit card number, home address)

# 5. Click "Suspicious Edges Only" filter to hide normal edges and only show suspicious connections

# 6. Use zoom and drag functions to adjust view
```

### Data Upload

The Web interface requires uploading graph data via CLI first to display properly:

```bash
# 1. Ensure engine is started first
python start.py

# 2. Use CLI to upload data and run detection
mpi-ring detect \
  --patients data/samples/demo_suspicious.csv \
  --visits data/samples/demo_visits.csv \
  --output output/

# 3. Open browser to access Web interface
open http://localhost:3000
```

### FAQ

**Q1: Engine startup failed, port already in use**
```bash
# Check port usage
netstat -an | grep 8080

# Kill the occupying process or specify another port
mpi-ring detect --engine-url http://localhost:8081
```

**Q2: Detection results are empty**
- Possible cause: Threshold set too high or no suspicious communities in data
- Solution: Lower threshold (e.g., `--threshold 5.0`) and re-detect

**Q3: CSV file read failed**
- Ensure file encoding is UTF-8
- Check if column names match requirements (`patient_id`, `name`, `id_card`, `visit_card`, `address`)
- Refer to sample file format in `data/samples/`

**Q4: Detection is slow with large data volume**
- Current version supports large dataset sampling (`--max-patients` parameter, coming soon)
- Recommended to process in batches (e.g., split data by month)

**Q5: Report garbled text**
- Ensure terminal encoding is set to UTF-8
- Or use `--format plain` parameter to export and view

## Data Format Adaptation Guide

This system supports importing multiple data formats, automatically recognizes CSV, JSON and Excel (.xlsx) files, and supports field name mapping configuration to adapt to different HIS system export formats.

### Supported Data Formats

| Format | Extension | Description |
|--------|-----------|-------------|
| CSV | .csv | Comma-separated values file, UTF-8 encoding |
| JSON | .json | JSON array format |
| Excel | .xlsx | Microsoft Excel 2007+ format |

### Standard Field Description

**Patient Master Index Fields:**

| Field | Description | Example |
|-------|-------------|---------|
| patient_id | Patient unique identifier | P00001 |
| name | Patient name | John Doe |
| id_card | ID card number | 110101199001011234 |
| visit_card | Visit card number | 83197857 |
| address | Home address | 123 Main Street, Dongcheng District, Beijing |
| phone | Contact phone | 13800138000 |
| birth_date | Birth date | 1990-01-01 |
| gender | Gender | Male/Female |

**Visit Record Fields:**

| Field | Description | Example |
|-------|-------------|---------|
| visit_id | Visit record unique identifier | V000001 |
| patient_id | Patient unique identifier | P00001 |
| visit_date | Visit date | 2024-03-14 |
| dept | Visit department | Emergency Department |
| visit_type | Visit type | Outpatient/Inpatient/Health Check |

### Field Name Mapping Configuration

Different HIS systems may export with different field names. You can configure mapping via `hospital_mappings.yaml` configuration file.

**Creating a Mapping Configuration File:**

```yaml
# hospital_mappings.yaml
patient_mapping:
  patient_id: "PID"          # Source field name -> Standard field name
  name: "PATIENT_NAME"
  id_card: "IDCARD_NO"
  visit_card: "CARD_NO"
  address: "HOME_ADDR"
  phone: "CONTACT_TEL"
  birth_date: "BIRTHDAY"
  gender: "SEX"

visit_mapping:
  visit_id: "VISIT_SN"
  patient_id: "PATIENT_PID"
  visit_date: "VISIT_DATE"
  dept: "DEPT_NAME"
  visit_type: "VISIT_TYPE"
```

**Using Mapping Configuration:**

```bash
# Python CLI with mapping configuration
mpi-ring detect \
  --patients data/his_export/patients.xlsx \
  --visits data/his_export/visits.xlsx \
  --output output/ \
  --config hospital_mappings.yaml

# Direct use of data_adapter.py
python -m src.data.data_adapter \
  --patients data/patients.xlsx \
  --visits data/visits.xlsx \
  --output graph.json \
  --mapping hospital_mappings.yaml
```

### Common HIS System Field Reference

See comments in `hospital_mappings.yaml` for reference mappings of the following systems:

- **HIS-A System** (e.g., Neusoft, Donghua, etc.)
- **HIS-B System** (e.g., Jiahe, Hangchuang, etc.)
- **Medical Insurance System** export format
- **Medical Record Front Page** export format

### Data Export Format

Method for exporting MySQL SELECT results to CSV:

```sql
-- Export patient data
SELECT PID AS patient_id,
       PATIENT_NAME AS name,
       IDCARD_NO AS id_card,
       CARD_NO AS visit_card,
       HOME_ADDR AS address,
       CONTACT_TEL AS phone,
       BIRTHDAY AS birth_date,
       SEX AS gender
FROM PATIENT_MASTER
INTO OUTFILE '/tmp/patients.csv'
FIELDS TERMINATED BY ','
ENCLOSED BY '"'
LINES TERMINATED BY '\n';

-- Export visit data
SELECT VISIT_SN AS visit_id,
       PATIENT_PID AS patient_id,
       VISIT_DATE AS visit_date,
       DEPT_NAME AS dept,
       VISIT_TYPE AS visit_type
FROM VIST_RECORD
INTO OUTFILE '/tmp/visits.csv'
FIELDS TERMINATED BY ','
ENCLOSED BY '"'
LINES TERMINATED BY '\n';
```

### Excel Data Preparation

When importing data from Excel files:

1. Ensure the first row is the header (field names)
2. Data starts from the second row
3. Ensure date format is unified (e.g., 2024-03-14)
4. Save in .xlsx format (do not use old .xls format)

## License

MIT License

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
