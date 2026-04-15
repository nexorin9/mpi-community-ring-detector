"""
患者数据适配层 - 读取患者主索引和就诊记录，转换为Golang图引擎所需的JSON图格式
支持 CSV、JSON、Excel (.xlsx) 格式，以及字段名映射配置
"""

import csv
import json
import os
from dataclasses import dataclass, asdict
from typing import List, Dict, Any, Union, Optional

try:
    import openpyxl
    HAS_OPENPYXL = True
except ImportError:
    HAS_OPENPYXL = False

import yaml


@dataclass
class PatientRecord:
    """患者主索引记录"""
    patient_id: str
    name: str
    id_card: str
    visit_card: str
    address: str
    phone: str = ""
    birth_date: str = ""
    gender: str = ""


@dataclass
class VisitRecord:
    """就诊记录"""
    visit_id: str
    patient_id: str
    visit_date: str
    dept: str
    visit_type: str = ""


# 默认字段映射（标准字段名）
DEFAULT_PATIENT_MAPPING = {
    'patient_id': 'patient_id',
    'name': 'name',
    'id_card': 'id_card',
    'visit_card': 'visit_card',
    'address': 'address',
    'phone': 'phone',
    'birth_date': 'birth_date',
    'gender': 'gender'
}

DEFAULT_VISIT_MAPPING = {
    'visit_id': 'visit_id',
    'patient_id': 'patient_id',
    'visit_date': 'visit_date',
    'dept': 'dept',
    'visit_type': 'visit_type'
}

# 全局字段映射配置
_patient_field_mapping: Dict[str, str] = DEFAULT_PATIENT_MAPPING.copy()
_visit_field_mapping: Dict[str, str] = DEFAULT_VISIT_MAPPING.copy()


def normalize_id(id_str: str) -> str:
    """
    标准化ID：去空格、转大写

    Args:
        id_str: 原始ID字符串

    Returns:
        标准化后的ID
    """
    return id_str.strip().upper()


def detect_file_format(filepath: str) -> str:
    """
    自动识别文件格式（CSV、JSON或Excel）

    Args:
        filepath: 文件路径

    Returns:
        'csv'、'json' 或 'excel'
    """
    ext = os.path.splitext(filepath)[1].lower()
    if ext == '.json':
        return 'json'
    elif ext == '.xlsx' or ext == '.xls':
        return 'excel'
    elif ext in ['.csv', '.txt']:
        return 'csv'
    else:
        # 尝试读取内容判断
        with open(filepath, 'r', encoding='utf-8') as f:
            first_char = f.read(1)
            if first_char == '{' or first_char == '[':
                return 'json'
        return 'csv'


def load_field_mapping(config_path: str) -> bool:
    """
    从 YAML 配置文件加载字段映射

    Args:
        config_path: 配置文件路径

    Returns:
        是否成功加载
    """
    global _patient_field_mapping, _visit_field_mapping

    if not os.path.exists(config_path):
        return False

    try:
        with open(config_path, 'r', encoding='utf-8') as f:
            config = yaml.safe_load(f)

        if config is None:
            return False

        # 加载患者字段映射
        if 'patient_mapping' in config:
            _patient_field_mapping = config['patient_mapping'].copy()

        # 加载就诊字段映射
        if 'visit_mapping' in config:
            _visit_field_mapping = config['visit_mapping'].copy()

        return True
    except Exception:
        return False


def get_field_mapping() -> tuple:
    """
    获取当前字段映射配置

    Returns:
        (患者字段映射, 就诊字段映射)
    """
    return _patient_field_mapping.copy(), _visit_field_mapping.copy()


def reset_field_mapping() -> None:
    """重置字段映射为默认值"""
    global _patient_field_mapping, _visit_field_mapping
    _patient_field_mapping = DEFAULT_PATIENT_MAPPING.copy()
    _visit_field_mapping = DEFAULT_VISIT_MAPPING.copy()


def _apply_patient_mapping(row: Dict[str, Any]) -> Dict[str, Any]:
    """
    将源数据字段映射到标准字段

    Args:
        row: 原始行数据（字典）

    Returns:
        映射后的行数据
    """
    mapped = {}
    for std_field, src_field in _patient_field_mapping.items():
        if src_field and src_field in row:
            mapped[std_field] = row[src_field]
        else:
            mapped[std_field] = ''
    return mapped


def _apply_visit_mapping(row: Dict[str, Any]) -> Dict[str, Any]:
    """
    将源数据字段映射到标准字段（就诊）

    Args:
        row: 原始行数据（字典）

    Returns:
        映射后的行数据
    """
    mapped = {}
    for std_field, src_field in _visit_field_mapping.items():
        if src_field and src_field in row:
            mapped[std_field] = row[src_field]
        else:
            mapped[std_field] = ''
    return mapped


def load_patients(filepath: str, field_mapping_config: Optional[str] = None) -> List[PatientRecord]:
    """
    读取患者主索引数据，支持CSV、JSON和Excel格式自动识别

    Args:
        filepath: 患者数据文件路径
        field_mapping_config: 字段映射配置文件路径（YAML），可选

    Returns:
        患者记录列表
    """
    if not os.path.exists(filepath):
        raise FileNotFoundError(f"患者数据文件不存在: {filepath}")

    # 加载字段映射配置
    if field_mapping_config:
        load_field_mapping(field_mapping_config)

    file_format = detect_file_format(filepath)

    if file_format == 'json':
        return _load_patients_json(filepath)
    elif file_format == 'excel':
        return _load_patients_excel(filepath)
    else:
        return _load_patients_csv(filepath)


def _load_patients_csv(filepath: str) -> List[PatientRecord]:
    """从CSV文件加载患者数据"""
    patients = []
    with open(filepath, 'r', encoding='utf-8') as f:
        reader = csv.DictReader(f)
        for row in reader:
            # 应用字段映射
            mapped = _apply_patient_mapping(row)
            patient = PatientRecord(
                patient_id=normalize_id(mapped.get('patient_id', '')),
                name=mapped.get('name', ''),
                id_card=normalize_id(mapped.get('id_card', '')),
                visit_card=normalize_id(mapped.get('visit_card', '')),
                address=mapped.get('address', ''),
                phone=mapped.get('phone', ''),
                birth_date=mapped.get('birth_date', ''),
                gender=mapped.get('gender', '')
            )
            patients.append(patient)
    return patients


def _load_patients_excel(filepath: str) -> List[PatientRecord]:
    """从Excel文件加载患者数据"""
    if not HAS_OPENPYXL:
        raise ImportError("需要安装 openpyxl 库来读取 Excel 文件: pip install openpyxl")

    patients = []
    wb = openpyxl.load_workbook(filepath, data_only=True)
    # 默认读取第一个工作表
    ws = wb.active

    # 读取表头
    headers = []
    for cell in ws[1]:
        headers.append(cell.value)

    # 读取数据行
    for row_idx, row in enumerate(ws.iter_rows(min_row=2, values_only=True), start=2):
        if all(v is None for v in row):
            continue  # 跳过空行

        row_dict = {}
        for header, value in zip(headers, row):
            if header is not None:
                row_dict[str(header)] = str(value) if value is not None else ''

        # 应用字段映射
        mapped = _apply_patient_mapping(row_dict)
        patient = PatientRecord(
            patient_id=normalize_id(mapped.get('patient_id', '')),
            name=mapped.get('name', ''),
            id_card=normalize_id(mapped.get('id_card', '')),
            visit_card=normalize_id(mapped.get('visit_card', '')),
            address=mapped.get('address', ''),
            phone=mapped.get('phone', ''),
            birth_date=mapped.get('birth_date', ''),
            gender=mapped.get('gender', '')
        )
        patients.append(patient)

    wb.close()
    return patients


def _load_patients_json(filepath: str) -> List[PatientRecord]:
    """从JSON文件加载患者数据"""
    with open(filepath, 'r', encoding='utf-8') as f:
        data = json.load(f)

    patients = []
    for item in data:
        # 应用字段映射
        mapped = _apply_patient_mapping(item)
        patient = PatientRecord(
            patient_id=normalize_id(mapped.get('patient_id', '')),
            name=mapped.get('name', ''),
            id_card=normalize_id(mapped.get('id_card', '')),
            visit_card=normalize_id(mapped.get('visit_card', '')),
            address=mapped.get('address', ''),
            phone=mapped.get('phone', ''),
            birth_date=mapped.get('birth_date', ''),
            gender=mapped.get('gender', '')
        )
        patients.append(patient)
    return patients


def load_visits(filepath: str, field_mapping_config: Optional[str] = None) -> List[VisitRecord]:
    """
    读取就诊记录数据，支持CSV、JSON和Excel格式自动识别

    Args:
        filepath: 就诊数据文件路径
        field_mapping_config: 字段映射配置文件路径（YAML），可选

    Returns:
        就诊记录列表
    """
    if not os.path.exists(filepath):
        raise FileNotFoundError(f"就诊数据文件不存在: {filepath}")

    # 加载字段映射配置
    if field_mapping_config:
        load_field_mapping(field_mapping_config)

    file_format = detect_file_format(filepath)

    if file_format == 'json':
        return _load_visits_json(filepath)
    elif file_format == 'excel':
        return _load_visits_excel(filepath)
    else:
        return _load_visits_csv(filepath)


def _load_visits_csv(filepath: str) -> List[VisitRecord]:
    """从CSV文件加载就诊数据"""
    visits = []
    with open(filepath, 'r', encoding='utf-8') as f:
        reader = csv.DictReader(f)
        for row in reader:
            # 应用字段映射
            mapped = _apply_visit_mapping(row)
            visit = VisitRecord(
                visit_id=normalize_id(mapped.get('visit_id', '')),
                patient_id=normalize_id(mapped.get('patient_id', '')),
                visit_date=mapped.get('visit_date', ''),
                dept=mapped.get('dept', ''),
                visit_type=mapped.get('visit_type', '')
            )
            visits.append(visit)
    return visits


def _load_visits_excel(filepath: str) -> List[VisitRecord]:
    """从Excel文件加载就诊数据"""
    if not HAS_OPENPYXL:
        raise ImportError("需要安装 openpyxl 库来读取 Excel 文件: pip install openpyxl")

    visits = []
    wb = openpyxl.load_workbook(filepath, data_only=True)
    ws = wb.active

    # 读取表头
    headers = []
    for cell in ws[1]:
        headers.append(cell.value)

    # 读取数据行
    for row_idx, row in enumerate(ws.iter_rows(min_row=2, values_only=True), start=2):
        if all(v is None for v in row):
            continue  # 跳过空行

        row_dict = {}
        for header, value in zip(headers, row):
            if header is not None:
                row_dict[str(header)] = str(value) if value is not None else ''

        # 应用字段映射
        mapped = _apply_visit_mapping(row_dict)
        visit = VisitRecord(
            visit_id=normalize_id(mapped.get('visit_id', '')),
            patient_id=normalize_id(mapped.get('patient_id', '')),
            visit_date=mapped.get('visit_date', ''),
            dept=mapped.get('dept', ''),
            visit_type=mapped.get('visit_type', '')
        )
        visits.append(visit)

    wb.close()
    return visits


def _load_visits_json(filepath: str) -> List[VisitRecord]:
    """从JSON文件加载就诊数据"""
    with open(filepath, 'r', encoding='utf-8') as f:
        data = json.load(f)

    visits = []
    for item in data:
        # 应用字段映射
        mapped = _apply_visit_mapping(item)
        visit = VisitRecord(
            visit_id=normalize_id(mapped.get('visit_id', '')),
            patient_id=normalize_id(mapped.get('patient_id', '')),
            visit_date=mapped.get('visit_date', ''),
            dept=mapped.get('dept', ''),
            visit_type=mapped.get('visit_type', '')
        )
        visits.append(visit)
    return visits


def export_to_graph_json(patients: List[PatientRecord],
                         visits: List[VisitRecord],
                         output_path: str) -> None:
    """
    将患者和就诊数据导出为Golang图引擎可读的JSON格式

    图格式（患者-就诊事件二部图）:
    {
        "nodes": [
            {"id": "P00001", "type": "patient", "name": "...", "id_card": "...", ...},
            {"id": "V000001", "type": "visit", "patient_id": "P00001", "visit_date": "...", ...}
        ],
        "edges": [
            {"source": "P00001", "target": "V000001", "type": "patient_visit"},
            {"source": "P00002", "target": "V000001", "type": "shared_visit_card"}
        ],
        "metadata": {
            "patient_count": 100,
            "visit_count": 500,
            "edge_count": 500
        }
    }

    Args:
        patients: 患者列表
        visits: 就诊列表
        output_path: 输出文件路径
    """
    # 构建节点列表
    nodes = []

    # 添加患者节点
    for p in patients:
        nodes.append({
            "id": p.patient_id,
            "type": "patient",
            "name": p.name,
            "id_card": p.id_card,
            "visit_card": p.visit_card,
            "address": p.address,
            "phone": p.phone,
            "birth_date": p.birth_date,
            "gender": p.gender
        })

    # 添加就诊节点
    for v in visits:
        nodes.append({
            "id": v.visit_id,
            "type": "visit",
            "patient_id": v.patient_id,
            "visit_date": v.visit_date,
            "dept": v.dept,
            "visit_type": v.visit_type
        })

    # 构建边列表（患者-就诊边）
    edges = []
    for v in visits:
        edges.append({
            "source": v.patient_id,
            "target": v.visit_id,
            "type": "patient_visit"
        })

    # 检测可疑边（同一就诊卡关联多个患者）
    visit_card_to_patients: Dict[str, List[str]] = {}
    for p in patients:
        if p.visit_card:
            if p.visit_card not in visit_card_to_patients:
                visit_card_to_patients[p.visit_card] = []
            visit_card_to_patients[p.visit_card].append(p.patient_id)

    # 添加共用就诊卡边
    for visit_card, patient_ids in visit_card_to_patients.items():
        if len(patient_ids) > 1:
            # 所有使用同一就诊卡的患者两两之间添加边
            for i in range(len(patient_ids)):
                for j in range(i + 1, len(patient_ids)):
                    edges.append({
                        "source": patient_ids[i],
                        "target": patient_ids[j],
                        "type": "shared_visit_card",
                        "visit_card": visit_card
                    })

    # 检测同身份证不同姓名边
    id_card_to_patients: Dict[str, List[Dict]] = {}
    for p in patients:
        if p.id_card:
            if p.id_card not in id_card_to_patients:
                id_card_to_patients[p.id_card] = []
            id_card_to_patients[p.id_card].append({
                "patient_id": p.patient_id,
                "name": p.name
            })

    # 添加同身份证边
    for id_card, patient_list in id_card_to_patients.items():
        if len(patient_list) > 1:
            for i in range(len(patient_list)):
                for j in range(i + 1, len(patient_list)):
                    edges.append({
                        "source": patient_list[i]["patient_id"],
                        "target": patient_list[j]["patient_id"],
                        "type": "same_id_card",
                        "id_card": id_card
                    })

    # 检测高地址重合边
    address_to_patients: Dict[str, List[str]] = {}
    for p in patients:
        if p.address:
            # 简化地址用于匹配（前10个字符作为关键地址）
            key_address = p.address[:10] if len(p.address) >= 10 else p.address
            if key_address not in address_to_patients:
                address_to_patients[key_address] = []
            address_to_patients[key_address].append(p.patient_id)

    # 添加高地址重合边
    for key_address, patient_ids in address_to_patients.items():
        if len(patient_ids) > 1:
            for i in range(len(patient_ids)):
                for j in range(i + 1, len(patient_ids)):
                    edges.append({
                        "source": patient_ids[i],
                        "target": patient_ids[j],
                        "type": "high_address_overlap",
                        "address_prefix": key_address
                    })

    # 构建图数据
    graph_data = {
        "nodes": nodes,
        "edges": edges,
        "metadata": {
            "patient_count": len(patients),
            "visit_count": len(visits),
            "edge_count": len(edges)
        }
    }

    # 确保输出目录存在
    os.makedirs(os.path.dirname(output_path) if os.path.dirname(output_path) else '.', exist_ok=True)

    # 写入文件
    with open(output_path, 'w', encoding='utf-8') as f:
        json.dump(graph_data, f, ensure_ascii=False, indent=2)


def load_graph_json(filepath: str) -> Dict[str, Any]:
    """
    从JSON文件加载图数据（用于Golang引擎输出回读）

    Args:
        filepath: 图数据文件路径

    Returns:
        图数据字典
    """
    with open(filepath, 'r', encoding='utf-8') as f:
        return json.load(f)


def main():
    """命令行入口用于测试"""
    import argparse

    parser = argparse.ArgumentParser(description='患者数据适配层 - 转换为Golang图引擎JSON格式')
    parser.add_argument('--patients', '-p', required=True, help='患者数据文件路径（支持 CSV/JSON/Excel）')
    parser.add_argument('--visits', '-v', required=True, help='就诊数据文件路径（支持 CSV/JSON/Excel）')
    parser.add_argument('--output', '-o', required=True, help='输出JSON文件路径')
    parser.add_argument('--mapping', '-m', default=None, help='字段映射配置文件路径（YAML）')

    args = parser.parse_args()

    print(f"加载患者数据: {args.patients}")
    patients = load_patients(args.patients, args.mapping)
    print(f"  加载了 {len(patients)} 条患者记录")

    print(f"加载就诊数据: {args.visits}")
    visits = load_visits(args.visits, args.mapping)
    print(f"  加载了 {len(visits)} 条就诊记录")

    print(f"导出图数据到: {args.output}")
    export_to_graph_json(patients, visits, args.output)
    print("  导出完成")


if __name__ == '__main__':
    main()