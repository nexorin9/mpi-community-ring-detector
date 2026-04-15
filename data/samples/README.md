# 示例数据集说明

本目录包含用于演示和测试患者身份串线社区检测系统的示例数据集。

## 文件说明

| 文件名 | 说明 | 患者数 | 就诊数 |
|--------|------|--------|--------|
| `demo_normal.csv` | 正常患者数据（无可疑模式） | 200 | 955 |
| `demo_suspicious.csv` | 含可疑串线患者数据 | 200 | 955 |
| `demo_visits.csv` | `demo_suspicious.csv` 对应的就诊记录 | - | 955 |
| `demo_visits_normal.csv` | `demo_normal.csv` 对应的就诊记录 | - | 955 |
| `demo_graph.json` | `demo_suspicious.csv` 转换的图格式（Golang引擎用） | 200 | 955 |
| `demo_normal_graph.json` | `demo_normal.csv` 转换的图格式 | 200 | 955 |
| `small_sample.csv` | 小规模测试数据 | 50 | ~250 |
| `medium_sample.csv` | 中等规模测试数据 | 500 | ~2500 |

## 数据格式

### 患者数据 CSV 格式

| 字段 | 类型 | 说明 |
|------|------|------|
| patient_id | 字符串 | 患者唯一标识（如 P00001） |
| name | 字符串 | 患者姓名 |
| id_card | 字符串 | 身份证号（18位） |
| visit_card | 字符串 | 就诊卡号（8位数字） |
| address | 字符串 | 家庭住址 |
| phone | 字符串 | 联系电话 |
| birth_date | 字符串 | 出生日期（YYYY-MM-DD） |
| gender | 字符串 | 性别（男/女） |

### 就诊记录 CSV 格式

| 字段 | 类型 | 说明 |
|------|------|------|
| visit_id | 字符串 | 就诊唯一标识（如 V000001） |
| patient_id | 字符串 | 患者标识（关联 patient_id） |
| visit_date | 字符串 | 就诊日期（YYYY-MM-DD） |
| dept | 字符串 | 就诊科室 |
| visit_type | 字符串 | 就诊类型（门诊/急诊/住院/体检） |

## 可疑模式说明

`demo_suspicious.csv` 包含以下注入的可疑模式：

1. **共用就诊卡双胞胎**（3人）
   - 患者 P00011、P00012、P00013 共用同一就诊卡
   - 形成 3 条 shared_visit_card 边

2. **高危地址重叠**（4人）
   - 患者 P00021、P00022、P00023、P00024 家庭住址高度相似
   - 同住"北京市朝阳区建国路1号A栋"
   - 形成 6 条 high_address_overlap 边（部分与正常随机重叠合并）

3. **同身份证不同姓名**（2人）
   - 患者 P00031 使用真实身份"P00031"
   - 患者 P00032 使用相同身份证号但姓名改为"李代桃僵"
   - 形成 1 条 same_id_card 边

## 使用方法

### 通过 Python CLI 使用

```bash
# 使用示例数据运行检测
mpi-ring detect \
  --patients data/samples/demo_suspicious.csv \
  --visits data/samples/demo_visits.csv \
  --output output/
```

### 通过数据适配层转换为 Golang 引擎格式

```bash
python -m mpi_ring.data.data_adapter \
  --patients data/samples/demo_suspicious.csv \
  --visits data/samples/demo_visits.csv \
  --output data/samples/demo_graph.json
```

## 统计信息

| 数据集 | 节点数 | 边数 | 可疑边数 |
|--------|--------|------|----------|
| demo_normal | 1155 | 966 | 11 (正常随机重叠) |
| demo_suspicious | 1155 | 974 | 19 (3共用卡+1同证+15地址重叠) |

注：节点数 = 患者数 + 就诊节点数；边数 = 患者-就诊边 + 可疑边