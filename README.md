# 患者身份串线社区检测系统

## 项目概述

**mpi-community-ring-detector** 是一种用于检测医院信息系统（HIS）中「患者身份串线」的可疑社区的系统。通过构建「患者-就诊事件」二部图，运用 Louvain 社区检测算法识别那些「应该独立却通过高危行为关联在一起」的可疑患者群，量化受影响病历/计费记录范围，为信息科和医保办提供排查依据。

## 核心问题

在大型医院中，偶尔会出现以下情况：
- 多张就诊卡绑定同一身份证（就诊卡共用）
- 同一身份证下出现不同姓名（冒名就医）
- 多个患者家庭住址高度重叠（疑似同一人）

这些「串线」行为会导致：
- 病历记录混淆，影响临床安全
- 医保结算出现异常，引发飞检风险
- 患者身份一致性校验失效

## 功能特性

### 核心检测
- **Louvain 社区检测**：自动发现高内聚的患者社区
- **异常边检测**：识别共用就诊卡、同身份证不同姓名、高地址重合等可疑模式
- **Blast Radius 量化**：计算每个可疑社区的影响范围（涉及病历数、计费金额等）

### 多端支持
- **Golang 图引擎**：高性能社区检测和异常评分计算
- **Python CLI**：数据适配层 + 命令行工具，支持脚本化批量检测
- **TypeScript CLI**：跨平台命令行工具
- **Web 可视化**：D3.js 力导向图 + Dashboard 看板

### 数据处理
- 支持 CSV/JSON/Excel (.xlsx) 格式的患者主索引和就诊记录
- 字段名映射配置，适配不同 HIS 系统导出格式
- 自动适配多种 HIS 数据导出格式
- 生成符合监管要求的排查报告

## 技术架构

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│ Python CLI  │────▶│ Golang API  │────▶│ TypeScript  │
│ (数据适配)  │     │ (图引擎)    │     │ CLI / Web   │
└─────────────┘     └─────────────┘     └─────────────┘
                            │
                            ▼
                    ┌─────────────┐
                    │ D3.js 可视化│
                    │ Dashboard   │
                    └─────────────┘
```

### 技术栈

| 组件 | 技术 |
|------|------|
| 图引擎 | Golang + gonum/graph |
| 社区检测 | Louvain 算法 |
| 数据适配 | Python 3 + pandas + openpyxl |
| CLI | Click (Python) + Commander.js (TS) |
| Web 服务 | Express + TypeScript |
| 可视化 | D3.js + ECharts |
| 字段映射 | YAML 配置文件 |

## 快速开始

### 环境要求

- Go 1.21+
- Python 3.9+
- Node.js 18+

### 安装

```bash
# 克隆项目
git clone <repository-url>
cd mpi-community-ring-detector

# 安装 Python 依赖（包括 openpyxl 用于 Excel 支持）
pip install -r requirements.txt

# 安装 Node.js 依赖
cd src/web && npm install

# 构建 Golang 引擎
cd src/go && go build -o mpi-ring-detect ./cmd/detect
```

### 使用示例

```bash
# 1. 生成模拟数据
python -m src.data.patient_generator --output data/samples/

# 2. 运行检测
mpi-ring detect --patients data/samples/patients.csv --visits data/samples/visits.csv --output output/

# 3. 查看报告
mpi-ring report --input output/detection_results.json

# 4. 启动 Web 可视化
cd src/web && npm run start
```

## 项目结构

```
mpi-community-ring-detector/
├── src/
│   ├── data/           # Python 数据层（患者生成器、适配器）
│   ├── go/             # Golang 图引擎（社区检测、异常评分）
│   │   ├── graph/      # 图构建与序列化
│   │   ├── community/  # Louvain 社区检测
│   │   ├── detection/  # 异常检测与 Blast Radius
│   │   ├── api/        # HTTP API 服务器
│   │   └── cmd/detect/ # 独立检测命令行入口
│   ├── cli/            # Python CLI 工具
│   └── web/            # TypeScript/Web 可视化
├── data/
│   └── samples/        # 示例数据集
├── README.md
└── requirements.txt
```

## 配置说明

检测参数可通过 `config.yaml` 配置：

```yaml
detection:
  anomaly_threshold: 10.0    # 异常评分阈值
  louvain_resolution: 1.0   # Louvain 分辨率参数

blast_radius:
  visit_weight: 10
  dept_weight: 5
  address_weight: 3
```

## 输出示例

```
=== 患者身份串线检测报告 ===
检测时间: 2024-01-15 14:30:00
数据规模: 500 患者, 2340 就诊记录

可疑社区排名:
#1  评分: 87.5  患者: 4人  可疑边: 6  影响: 23就诊  模式: 共用就诊卡
#2  评分: 65.0  患者: 3人  可疑边: 4  影响: 15就诊  模式: 同身份证不同姓名
#3  评分: 42.0  患者: 2人  可疑边: 2  影响: 8就诊   模式: 高地址重合

建议排查优先级:
1. 社区 #1 (患者 P0042, P0058, P0103, P0156) - 共用就诊卡风险最高
2. 社区 #2 (患者 P0078, P0089, P0120) - 同身份证不同姓名
3. 社区 #3 (患者 P0021, P0034) - 高地址重合
```

## 适用场景

- **信息科**：日常 HIS 运维中的患者身份一致性排查
- **医保办**：结算异常溯源、飞检前自查
- **医务科**：医疗质量控制中的患者身份识别
- **等级评审**：数据一致性合规准备

## CLI 使用说明

本项目提供两套 CLI 工具：Python CLI 和 TypeScript CLI，功能完全一致。

### 全局命令

```bash
# Python CLI
mpi-ring <command>

# TypeScript CLI
mpi-ring-ts <command>
```

### detect — 执行检测

检测患者身份串线社区，输出可疑社区列表和异常评分。

```bash
mpi-ring detect --patients <患者数据文件> --visits <就诊数据文件> --output <输出目录>
```

**主要参数：**

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `--patients FILE` | 患者主索引数据文件（CSV/JSON） | 必填 |
| `--visits FILE` | 就诊记录数据文件（CSV/JSON） | 必填 |
| `--output DIR` | 检测结果输出目录 | `output/` |
| `--threshold SCORE` | 异常评分阈值，低于此值的社区被过滤 | `10.0` |
| `--engine-url URL` | Golang 图引擎 API 地址 | `http://localhost:8080` |
| `--config FILE` | 自定义配置文件（YAML） | `config.yaml` |
| `--format FORMAT` | 输出格式：`json`、`csv`、`table` | `json` |
| `--verbose` | 显示详细日志 | false |

**数据类型说明：**

- `patients` 文件需包含：`patient_id`, `name`, `id_card`, `visit_card`, `address`
- `visits` 文件需包含：`visit_id`, `patient_id`, `visit_date`, `dept`

**示例：**

```bash
# 基础检测（使用示例数据）
mpi-ring detect --patients data/samples/demo_suspicious.csv --visits data/samples/demo_visits.csv --output output/

# 高灵敏度检测（降低阈值，检出更多可疑社区）
mpi-ring detect --patients data/samples/demo_suspicious.csv --visits data/samples/demo_visits.csv --output output/ --threshold 5.0

# 连接远程引擎
mpi-ring detect --patients data/samples/demo_suspicious.csv --visits data/samples/demo_visits.csv --output output/ --engine-url http://192.168.1.100:8080
```

### report — 生成报告

基于已有检测结果生成彩色报告。

```bash
mpi-ring report --input <检测结果文件>
```

**主要参数：**

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `--input FILE` | 检测结果 JSON 文件 | 必填 |
| `--limit N` | 显示的可疑社区数量上限 | `10` |
| `--output FILE` | 输出到文件（默认输出到终端） | - |
| `--format FORMAT` | 输出格式：`color`（彩色）、`plain`（纯文本） | `color` |

**示例：**

```bash
# 终端查看报告
mpi-ring report --input output/detection_results.json

# 限制显示前 5 个可疑社区
mpi-ring report --input output/detection_results.json --limit 5

# 导出纯文本报告
mpi-ring report --input output/detection_results.json --format plain --output report.txt
```

### export — 导出数据

将检测结果导出为指定格式。

```bash
mpi-ring export --input <检测结果文件> --output <输出文件> --format <格式>
```

**主要参数：**

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `--input FILE` | 检测结果 JSON 文件 | 必填 |
| `--output FILE` | 导出目标文件路径 | 必填 |
| `--format FORMAT` | 导出格式：`json`、`csv`、`excel` | `json` |

**示例：**

```bash
# 导出为 CSV（便于在 Excel 中分析）
mpi-ring export --input output/detection_results.json --output suspicious_communities.csv --format csv

# 导出为 JSON
mpi-ring export --input output/detection_results.json --output result.json --format json
```

### status — 查看引擎状态

查看 Golang 图引擎的运行状态。

```bash
mpi-ring status
```

**示例输出：**

```
引擎状态: 运行中
引擎版本: 1.0.0
API 地址: http://localhost:8080
最后检测: 2024-01-15 14:30:00
```

## 使用示例

### 示例 1：正常检测流程

```bash
# 步骤 1：确保引擎运行（如未自动启动）
python start.py

# 步骤 2：执行检测
mpi-ring detect --patients data/samples/demo_suspicious.csv --visits data/samples/demo_visits.csv --output output/

# 步骤 3：查看报告
mpi-ring report --input output/detection_results.json

# 步骤 4：导出结果
mpi-ring export --input output/detection_results.json --output report.csv --format csv
```

### 示例 2：批量检测

```bash
# 假设有多个时间段的数据
for date in 20240101 20240102 20240103; do
  mpi-ring detect \
    --patients data/patients_${date}.csv \
    --visits data/visits_${date}.csv \
    --output output/${date}/ \
    --threshold 8.0
done

# 汇总所有报告
mpi-ring report --input output/20240101/detection_results.json --limit 20 > daily_reports.txt
```

### 示例 3：自定义阈值与配置

```bash
# 使用自定义配置文件
cat > my_config.yaml << 'EOF'
detection:
  anomaly_threshold: 15.0
  louvain_resolution: 0.8

blast_radius:
  visit_weight: 10
  dept_weight: 5
  address_weight: 3
EOF

# 使用自定义配置运行检测
mpi-ring detect \
  --patients data/samples/demo_suspicious.csv \
  --visits data/samples/demo_visits.csv \
  --output output/high_threshold/ \
  --config my_config.yaml \
  --verbose
```

## Web 可视化使用说明

本项目提供两套 Web 可视化界面：**数据看板（Dashboard）** 和 **图可视化（Graph View）**。

### 启动方式

**方式一：使用 start.py（推荐）**

```bash
# 在项目根目录运行
python start.py
```

`start.py` 会自动检测并启动 Golang 图引擎和 Web 服务。

**方式二：使用 Docker**

```bash
# 启动所有服务
docker-compose up

# 或以后台模式启动
docker-compose up -d
```

**方式三：手动启动**

```bash
# 终端 1：启动 Golang 引擎
cd src/go && go run ./cmd/detect/main.go

# 终端 2：启动 Node.js Web 服务
cd src/web && npm run start
```

### 访问地址

| 服务 | 地址 |
|------|------|
| Dashboard（数据看板） | http://localhost:3000 |
| Graph View（图可视化） | http://localhost:3000/index.html |
| API 接口 | http://localhost:3000/api/* |

### Dashboard 数据看板

Dashboard 页面展示检测结果的汇总视图，适合快速了解整体情况。

**功能说明：**

| 功能 | 说明 |
|------|------|
| 统计卡片 | 显示总患者数、总就诊数、检测社区数、异常社区数、可疑边总数 |
| 影响范围柱状图 | 按患者数或就诊数展示各社区的影响范围 |
| 异常模式分布 | 饼图展示共用就诊卡、同身份证、高危地址等模式的分布 |
| 可疑社区排名 | 可搜索、可排序的社区列表，含评分、患者数、就诊数、异常模式 |
| 时间范围筛选 | 按全部/7天/30天/90天筛选数据 |
| 黑暗模式切换 | 点击顶部 ◐ 按钮切换明暗主题 |
| 查看详情 | 点击社区所在行的「查看详情」按钮，跳转到图视图并自动选中该社区 |

**操作示例：**

```bash
# 1. 启动服务后，浏览器打开
open http://localhost:3000

# 2. 等待数据加载，查看统计卡片了解整体情况

# 3. 在「可疑社区排名」表格中搜索特定社区
#    例如搜索 "共用就诊卡" 筛选相关社区

# 4. 点击「查看详情」跳转到图视图查看该社区的详细网络结构
```

### Graph View 图可视化

Graph View 页面展示患者-就诊事件的力导向图，适合深入分析可疑社区的网络结构。

**功能说明：**

| 功能 | 说明 |
|------|------|
| 节点筛选 | 侧边栏可切换显示/隐藏患者节点、就诊节点、可疑边 |
| 可疑社区列表 | 侧边栏显示所有检测到的可疑社区，点击选中 |
| 节点悬停 | 鼠标悬停节点显示患者或就诊记录的详细信息 |
| 拖拽节点 | 拖拽节点可调整布局 |
| 缩放 | 使用 +/− 按钮或滚轮缩放视图 |
| 重置视图 | 点击 ⊙ 按钮恢复默认视图 |
| 全屏模式 | 点击 ⛶ 按钮进入全屏 |
| 图例 | 右下角显示节点和边的颜色含义 |

**节点和边说明：**

| 元素 | 颜色 | 说明 |
|------|------|------|
| 患者节点 | 蓝色圆点 | 代表患者身份 |
| 就诊节点 | 绿色圆点 | 代表一次就诊记录 |
| 共用就诊卡边 | 红色线 | 两个患者共用同一就诊卡 |
| 同身份证边 | 橙色线 | 两个患者使用同一身份证 |
| 高危地址边 | 黄色线 | 两个患者家庭住址高度重叠 |

**操作示例：**

```bash
# 1. 打开图可视化页面
open http://localhost:3000/index.html

# 2. 查看右下角图例，了解颜色含义

# 3. 从侧边栏「可疑社区」列表点击某个社区
#    图视图中会高亮显示该社区的网络结构

# 4. 鼠标悬停在患者节点上，查看患者详细信息
#    （身份证号、就诊卡号、家庭住址）

# 5. 点击「仅可疑边」筛选，隐藏正常边，只看可疑连接

# 6. 使用缩放和拖拽功能调整视图
```

### 数据上传

Web 界面需要先通过 CLI 上传图数据，才能正常显示：

```bash
# 1. 先确保引擎已启动
python start.py

# 2. 使用 CLI 上传数据并执行检测
mpi-ring detect \
  --patients data/samples/demo_suspicious.csv \
  --visits data/samples/demo_visits.csv \
  --output output/

# 3. 打开浏览器访问 Web 界面
open http://localhost:3000
```

### 常见问题

**Q1：引擎启动失败，提示端口被占用**
```bash
# 检查端口占用
netstat -an | grep 8080

# 杀死占用进程或指定其他端口
mpi-ring detect --engine-url http://localhost:8081
```

**Q2：检测结果为空**
- 可能原因：阈值设置过高或数据中无可疑社区
- 解决方案：降低阈值（如 `--threshold 5.0`）重新检测

**Q3：CSV 文件读取失败**
- 确保文件编码为 UTF-8
- 检查列名是否与要求一致（`patient_id`, `name`, `id_card`, `visit_card`, `address`）
- 可参考 `data/samples/` 中的示例文件格式

**Q4：数据量较大时检测较慢**
- 当前版本支持大数据集采样（`--max-patients` 参数，即将上线）
- 建议分批处理（如按月份拆分数据）

**Q5：报告乱码**
- 确保终端编码设置为 UTF-8
- 或使用 `--format plain` 参数导出后查看

## 数据格式适配说明

本系统支持多种数据格式导入，可自动识别 CSV、JSON 和 Excel (.xlsx) 文件，并支持字段名映射配置以适配不同 HIS 系统的导出格式。

### 支持的数据格式

| 格式 | 扩展名 | 说明 |
|------|--------|------|
| CSV | .csv | 逗号分隔值文件，UTF-8 编码 |
| JSON | .json | JSON 数组格式 |
| Excel | .xlsx | Microsoft Excel 2007+ 格式 |

### 标准字段说明

**患者主索引字段：**

| 字段名 | 说明 | 示例 |
|--------|------|------|
| patient_id | 患者唯一标识 | P00001 |
| name | 患者姓名 | 张三 |
| id_card | 身份证号 | 110101199001011234 |
| visit_card | 就诊卡号 | 83197857 |
| address | 家庭住址 | 北京市东城区新华路2号楼 |
| phone | 联系电话 | 13800138000 |
| birth_date | 出生日期 | 1990-01-01 |
| gender | 性别 | 男/女 |

**就诊记录字段：**

| 字段名 | 说明 | 示例 |
|--------|------|------|
| visit_id | 就诊记录唯一标识 | V000001 |
| patient_id | 患者唯一标识 | P00001 |
| visit_date | 就诊日期 | 2024-03-14 |
| dept | 就诊科室 | 急诊科 |
| visit_type | 就诊类型 | 门诊/住院/体检 |

### 字段名映射配置

不同 HIS 系统导出的字段名可能不同，可通过 `hospital_mappings.yaml` 配置文件进行映射。

**创建映射配置文件：**

```yaml
# hospital_mappings.yaml
patient_mapping:
  patient_id: "PID"          # 源字段名 -> 标准字段名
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

**使用映射配置：**

```bash
# Python CLI 使用映射配置
mpi-ring detect \
  --patients data/his_export/patients.xlsx \
  --visits data/his_export/visits.xlsx \
  --output output/ \
  --config hospital_mappings.yaml

# 直接使用 data_adapter.py
python -m src.data.data_adapter \
  --patients data/patients.xlsx \
  --visits data/visits.xlsx \
  --output graph.json \
  --mapping hospital_mappings.yaml
```

### 常见 HIS 系统字段参考

详见 `hospital_mappings.yaml` 文件中的注释，包含以下系统的参考映射：

- **HIS-A 系统**（如东软、东华等）
- **HIS-B 系统**（如嘉禾、杭创等）
- **医保系统**导出格式
- **病案首页**导出格式

### 数据导出格式

MySQL SELECT 结果导出为 CSV 的方法：

```sql
-- 导出患者数据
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

-- 导出就诊数据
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

### Excel 数据准备

从 Excel 文件导入数据时：

1. 确保第一行为表头（字段名）
2. 数据从第二行开始
3. 确保日期格式统一（如 2024-03-14）
4. 保存为 .xlsx 格式（不要使用 .xls 旧格式）

## 许可证

MIT License

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
