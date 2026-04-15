"""
患者数据模拟器 - 生成模拟患者主索引(MPI)数据和就诊记录
用于测试患者身份串线社区检测算法
"""

import csv
import json
import random
import hashlib
from datetime import datetime, timedelta
from typing import List, Dict, Any, Tuple
from dataclasses import dataclass, asdict
import os


@dataclass
class PatientRecord:
    """患者主索引记录"""
    patient_id: str
    name: str
    id_card: str
    visit_card: str
    address: str
    phone: str
    birth_date: str
    gender: str


@dataclass
class VisitRecord:
    """就诊记录"""
    visit_id: str
    patient_id: str
    visit_date: str
    dept: str
    visit_type: str


# 姓氏和名字库
SURNAMES = [
    '王', '李', '张', '刘', '陈', '杨', '黄', '赵', '周', '吴',
    '徐', '孙', '马', '朱', '胡', '郭', '林', '何', '高', '梁',
    '郑', '罗', '宋', '谢', '唐', '韩', '曹', '许', '邓', '萧'
]

GIVEN_NAMES = [
    '伟', '芳', '娜', '秀英', '敏', '静', '丽', '强', '磊', '军',
    '洋', '勇', '艳', '杰', '涛', '明', '超', '秀兰', '霞', '平',
    '刚', '桂英', '华', '建', '云', '海', '梅', '婷', '玉', '慧',
    '飞', '鹏', '红', '琴', '萍', '丽', '志强', '丹', '玲', '波'
]

# 科室列表
DEPTS = [
    '内科', '外科', '儿科', '妇产科', '骨科', '神经科', '心内科',
    '呼吸科', '消化科', '泌尿科', '眼科', '耳鼻喉科', '皮肤科',
    '急诊科', 'ICU', '中医科', '康复科', '口腔科', '麻醉科', '放射科'
]

VISIT_TYPES = ['门诊', '急诊', '住院', '体检']

# 地址前缀库
ADDRESS_PREFIXES = [
    '北京市朝阳区', '北京市海淀区', '北京市东城区', '北京市西城区',
    '上海市浦东新区', '上海市徐汇区', '上海市静安区', '上海市黄浦区',
    '广州市天河区', '广州市越秀区', '深圳市福田区', '深圳市南山区',
    '杭州市西湖区', '杭州市滨江区', '成都市武侯区', '武汉市江汉区',
    '南京市鼓楼区', '西安市雁塔区', '重庆市渝北区', '天津市河西区'
]

# 地址后缀
ADDRESS_STREETS = [
    '建国路', '中山路', '人民路', '解放路', '和平路', '长江路',
    '黄河路', '南京路', '北京路', '上海路', '建设路', '文化路',
    '东风路', '新华路', '胜利路', '友谊路', '民主路', '光明路'
]

# 地址详情
ADDRESS_DETAILS = [
    '1号楼', '2号楼', '3号楼', '5号楼', '10号楼',
    'A栋', 'B栋', 'C栋', '甲单元', '乙单元', '丙单元',
    '101室', '202室', '303室', '1201室', '1502室'
]


def generate_patients(n: int, seed: int = 42) -> List[PatientRecord]:
    """
    生成患者主索引数据

    Args:
        n: 生成患者数量
        seed: 随机种子，保证可复现

    Returns:
        患者记录列表
    """
    random.seed(seed)

    patients = []
    for i in range(n):
        patient_id = f"P{i+1:05d}"

        # 生成姓名（可能重复，但id_card唯一）
        name = random.choice(SURNAMES) + random.choice(GIVEN_NAMES)
        if random.random() < 0.1:  # 10%概率生成双字名
            name += random.choice(GIVEN_NAMES)

        # 生成身份证号（18位，中国格式）
        birth_year = random.randint(1940, 2010)
        birth_month = random.randint(1, 12)
        birth_day = random.randint(1, 28)
        birth_date = f"{birth_year:04d}-{birth_month:02d}-{birth_day:02d}"

        # 地区代码（前6位，随机选取常见地区）
        area_codes = [
            '110101', '110105', '310101', '310104', '440103',
            '440104', '330102', '330105', '510104', '420102'
        ]
        area_code = random.choice(area_codes)

        # 顺序码（3位，随机）
        seq_code = f"{random.randint(0, 999):03d}"

        # 校验码（通过前17位计算）
        id_card_17 = area_code + f"{birth_year}{birth_month:02d}{birth_day:02d}" + seq_code
        id_card = id_card_17 + calculate_checksum(id_card_17)

        # 生成就诊卡号（8位数字）
        visit_card = f"{random.randint(10000000, 99999999)}"

        # 生成地址
        address = (random.choice(ADDRESS_PREFIXES) +
                   random.choice(ADDRESS_STREETS) +
                   random.choice(ADDRESS_DETAILS))

        # 生成手机号
        phone = f"1{random.choice(['3','5','7','8','9'])}{random.randint(100000000, 999999999)}"

        # 性别
        gender = '男' if int(id_card[-2]) % 2 == 1 else '女'

        patient = PatientRecord(
            patient_id=patient_id,
            name=name,
            id_card=id_card,
            visit_card=visit_card,
            address=address,
            phone=phone,
            birth_date=birth_date,
            gender=gender
        )
        patients.append(patient)

    return patients


def calculate_checksum(id_17: str) -> str:
    """计算身份证校验码"""
    weights = [7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2]
    check_codes = ['1', '0', 'X', '9', '8', '7', '6', '5', '4', '3', '2']

    total = sum(int(id_17[i]) * weights[i] for i in range(17))
    return check_codes[total % 11]


def generate_visits(patients: List[PatientRecord],
                   avg_visits_per_patient: int = 5) -> List[VisitRecord]:
    """
    生成就诊记录

    Args:
        patients: 患者列表
        avg_visits_per_patient: 每个患者的平均就诊次数

    Returns:
        就诊记录列表
    """
    random.seed(43)  # 不同于患者的种子，保证数据独立

    visits = []
    visit_counter = 1

    base_date = datetime(2024, 1, 1)

    for patient in patients:
        # 每个患者的就诊次数遵循泊松分布
        num_visits = max(1, int(random.gauss(avg_visits_per_patient, 2)))

        for _ in range(num_visits):
            # 随机就诊日期（2024年内）
            days_offset = random.randint(0, 365)
            visit_date = (base_date + timedelta(days=days_offset)).strftime("%Y-%m-%d")

            visit_id = f"V{visit_counter:06d}"
            dept = random.choice(DEPTS)
            visit_type = random.choice(VISIT_TYPES)

            visit = VisitRecord(
                visit_id=visit_id,
                patient_id=patient.patient_id,
                visit_date=visit_date,
                dept=dept,
                visit_type=visit_type
            )
            visits.append(visit)
            visit_counter += 1

    return visits


def inject_suspicious_patterns(patients: List[PatientRecord],
                                visits: List[VisitRecord]) -> Tuple[List[PatientRecord], List[VisitRecord]]:
    """
    注入三类异常模式：
    1. 共用就诊卡双胞胎：多个患者使用同一就诊卡
    2. 高危地址重叠：多个患者家庭住址高度相似
    3. 同身份证不同姓名：同一身份证号对应不同姓名

    Args:
        patients: 原始患者列表
        visits: 原始就诊列表

    Returns:
        修改后的患者列表和就诊列表
    """
    random.seed(100)  # 固定种子保证可复现

    patients = list(patients)  # 复制，避免修改原列表
    visits = list(visits)

    # ===== 模式1: 共用就诊卡双胞胎 =====
    # 选择3个患者，让他们共用同一就诊卡
    twin_indices = [10, 11, 12]
    shared_visit_card = patients[twin_indices[0]].visit_card

    for idx in twin_indices[1:]:
        old_card = patients[idx].visit_card
        patients[idx] = PatientRecord(
            patient_id=patients[idx].patient_id,
            name=patients[idx].name + "(异常)",
            id_card=patients[idx].id_card,
            visit_card=shared_visit_card,  # 共用就诊卡
            address=patients[idx].address,
            phone=patients[idx].phone,
            birth_date=patients[idx].birth_date,
            gender=patients[idx].gender
        )

    # ===== 模式2: 高危地址重叠 =====
    # 选择4个患者，让他们地址高度相似（同一小区）
    overlap_indices = [20, 21, 22, 23]
    shared_address = "北京市朝阳区建国路1号A栋"

    for idx in overlap_indices:
        patients[idx] = PatientRecord(
            patient_id=patients[idx].patient_id,
            name=patients[idx].name + "(异常)",
            id_card=patients[idx].id_card,
            visit_card=patients[idx].visit_card,
            address=shared_address,  # 高危地址重叠
            phone=patients[idx].phone,
            birth_date=patients[idx].birth_date,
            gender=patients[idx].gender
        )

    # ===== 模式3: 同身份证不同姓名 =====
    # 选择2个患者，让他们使用同一身份证但姓名不同
    same_id_indices = [30, 31]
    shared_id_card = patients[same_id_indices[0]].id_card

    patients[same_id_indices[1]] = PatientRecord(
        patient_id=patients[same_id_indices[1]].patient_id,
        name="李代桃僵",  # 故意使用不同的名字
        id_card=shared_id_card,  # 同身份证
        visit_card=patients[same_id_indices[1]].visit_card,
        address=patients[same_id_indices[1]].address,
        phone=patients[same_id_indices[1]].phone,
        birth_date=patients[same_id_indices[1]].birth_date,
        gender=patients[same_id_indices[1]].gender
    )

    return patients, visits


def save_simulated_data(output_dir: str,
                        patients: List[PatientRecord],
                        visits: List[VisitRecord],
                        file_format: str = 'csv') -> Dict[str, str]:
    """
    保存模拟数据为CSV或JSON格式

    Args:
        output_dir: 输出目录
        patients: 患者列表
        visits: 就诊列表
        file_format: 'csv' 或 'json'

    Returns:
        生成的文件路径字典
    """
    os.makedirs(output_dir, exist_ok=True)

    files = {}

    if file_format == 'csv':
        # 保存患者数据
        patients_file = os.path.join(output_dir, 'patients.csv')
        with open(patients_file, 'w', newline='', encoding='utf-8') as f:
            writer = csv.writer(f)
            writer.writerow(['patient_id', 'name', 'id_card', 'visit_card',
                           'address', 'phone', 'birth_date', 'gender'])
            for p in patients:
                writer.writerow([p.patient_id, p.name, p.id_card, p.visit_card,
                               p.address, p.phone, p.birth_date, p.gender])
        files['patients'] = patients_file

        # 保存就诊数据
        visits_file = os.path.join(output_dir, 'visits.csv')
        with open(visits_file, 'w', newline='', encoding='utf-8') as f:
            writer = csv.writer(f)
            writer.writerow(['visit_id', 'patient_id', 'visit_date', 'dept', 'visit_type'])
            for v in visits:
                writer.writerow([v.visit_id, v.patient_id, v.visit_date, v.dept, v.visit_type])
        files['visits'] = visits_file

    else:  # json
        # 保存患者数据
        patients_file = os.path.join(output_dir, 'patients.json')
        with open(patients_file, 'w', encoding='utf-8') as f:
            json.dump([asdict(p) for p in patients], f, ensure_ascii=False, indent=2)
        files['patients'] = patients_file

        # 保存就诊数据
        visits_file = os.path.join(output_dir, 'visits.json')
        with open(visits_file, 'w', encoding='utf-8') as f:
            json.dump([asdict(v) for v in visits], f, ensure_ascii=False, indent=2)
        files['visits'] = visits_file

    return files


def generate_dataset(n: int, suspicious: bool = True,
                    seed: int = 42) -> Tuple[List[PatientRecord], List[VisitRecord]]:
    """
    生成完整数据集

    Args:
        n: 患者数量
        suspicious: 是否注入可疑模式
        seed: 随机种子

    Returns:
        (患者列表, 就诊列表)
    """
    patients = generate_patients(n, seed)
    visits = generate_visits(patients)

    if suspicious:
        patients, visits = inject_suspicious_patterns(patients, visits)

    return patients, visits


def main():
    """命令行入口"""
    import argparse

    parser = argparse.ArgumentParser(description='生成模拟患者数据')
    parser.add_argument('--output', '-o', default='data/samples',
                       help='输出目录')
    parser.add_argument('--patients', '-n', type=int, default=50,
                       help='患者数量')
    parser.add_argument('--suspicious', '-s', action='store_true', default=True,
                       help='注入可疑模式')
    parser.add_argument('--format', '-f', choices=['csv', 'json', 'both'],
                       default='csv', help='输出格式')

    args = parser.parse_args()

    print(f"生成 {args.patients} 个患者数据...")

    patients, visits = generate_dataset(args.patients, args.suspicious)

    if args.format in ['csv', 'both']:
        files = save_simulated_data(args.output, patients, visits, 'csv')
        print(f"CSV文件已保存:")
        print(f"  患者: {files['patients']}")
        print(f"  就诊: {files['visits']}")

    if args.format in ['json', 'both']:
        files = save_simulated_data(args.output, patients, visits, 'json')
        print(f"JSON文件已保存:")
        print(f"  患者: {files['patients']}")
        print(f"  就诊: {files['visits']}")

    print(f"\n统计信息:")
    print(f"  患者总数: {len(patients)}")
    print(f"  就诊总数: {len(visits)}")
    print(f"  可疑模式: {'已注入' if args.suspicious else '未注入'}")


if __name__ == '__main__':
    main()