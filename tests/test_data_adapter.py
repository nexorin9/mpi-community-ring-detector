"""
患者数据适配层单元测试
测试 CSV、JSON、Excel 格式加载，字段映射配置，以及图数据导出
"""

import csv
import json
import os
import sys
import tempfile
import shutil

# 确保可以导入 data_adapter
sys.path.insert(0, os.path.join(os.path.dirname(__file__), '..', 'src', 'data'))

import data_adapter


class TestNormalizeId:
    """测试 normalize_id 函数"""

    def test_normalize_id_basic(self):
        assert data_adapter.normalize_id("P001") == "P001"

    def test_normalize_id_with_spaces(self):
        assert data_adapter.normalize_id("  P001  ") == "P001"

    def test_normalize_id_lowercase(self):
        assert data_adapter.normalize_id("p001") == "P001"

    def test_normalize_id_mixed_case(self):
        assert data_adapter.normalize_id("pOoL123") == "POOL123"

    def test_normalize_id_empty(self):
        assert data_adapter.normalize_id("") == ""


class TestDetectFileFormat:
    """测试 detect_file_format 函数"""

    def test_detect_csv(self):
        assert data_adapter.detect_file_format("data.csv") == "csv"

    def test_detect_json(self):
        assert data_adapter.detect_file_format("data.json") == "json"

    def test_detect_excel_xlsx(self):
        assert data_adapter.detect_file_format("data.xlsx") == "excel"

    def test_detect_excel_xls(self):
        assert data_adapter.detect_file_format("data.xls") == "excel"

    def test_detect_txt_as_csv(self):
        assert data_adapter.detect_file_format("data.txt") == "csv"


class TestPatientRecord:
    """测试 PatientRecord 数据类"""

    def test_patient_record_creation(self):
        patient = data_adapter.PatientRecord(
            patient_id="P001",
            name="张三",
            id_card="110101199001011234",
            visit_card="VC001",
            address="北京市朝阳区"
        )
        assert patient.patient_id == "P001"
        assert patient.name == "张三"
        assert patient.id_card == "110101199001011234"
        assert patient.visit_card == "VC001"
        assert patient.address == "北京市朝阳区"

    def test_patient_record_defaults(self):
        patient = data_adapter.PatientRecord(
            patient_id="P001",
            name="张三",
            id_card="110101199001011234",
            visit_card="VC001",
            address="北京市朝阳区"
        )
        assert patient.phone == ""
        assert patient.birth_date == ""
        assert patient.gender == ""


class TestVisitRecord:
    """测试 VisitRecord 数据类"""

    def test_visit_record_creation(self):
        visit = data_adapter.VisitRecord(
            visit_id="V001",
            patient_id="P001",
            visit_date="2024-01-01",
            dept="内科",
            visit_type="门诊"
        )
        assert visit.visit_id == "V001"
        assert visit.patient_id == "P001"
        assert visit.visit_date == "2024-01-01"
        assert visit.dept == "内科"
        assert visit.visit_type == "门诊"


class TestLoadPatientsCSV:
    """测试 CSV 格式加载患者数据"""

    def setup_method(self):
        """每个测试方法前创建临时文件"""
        self.temp_dir = tempfile.mkdtemp()
        self.temp_csv = os.path.join(self.temp_dir, "patients.csv")

    def teardown_method(self):
        """每个测试方法后清理"""
        if os.path.exists(self.temp_dir):
            shutil.rmtree(self.temp_dir)
        data_adapter.reset_field_mapping()

    def test_load_patients_csv_basic(self):
        """测试基本 CSV 加载"""
        with open(self.temp_csv, 'w', encoding='utf-8', newline='') as f:
            writer = csv.DictWriter(f, fieldnames=[
                'patient_id', 'name', 'id_card', 'visit_card', 'address', 'phone', 'birth_date', 'gender'
            ])
            writer.writeheader()
            writer.writerow({
                'patient_id': 'P001',
                'name': '张三',
                'id_card': '110101199001011234',
                'visit_card': 'VC001',
                'address': '北京市朝阳区',
                'phone': '13800138000',
                'birth_date': '1990-01-01',
                'gender': '男'
            })

        patients = data_adapter.load_patients(self.temp_csv)
        assert len(patients) == 1
        assert patients[0].patient_id == "P001"
        assert patients[0].name == "张三"
        assert patients[0].id_card == "110101199001011234"

    def test_load_patients_csv_multiple(self):
        """测试加载多条患者记录"""
        with open(self.temp_csv, 'w', encoding='utf-8', newline='') as f:
            writer = csv.DictWriter(f, fieldnames=['patient_id', 'name', 'id_card', 'visit_card', 'address'])
            writer.writeheader()
            writer.writerow({'patient_id': 'P001', 'name': '张三', 'id_card': 'ID001', 'visit_card': 'VC001', 'address': '北京'})
            writer.writerow({'patient_id': 'P002', 'name': '李四', 'id_card': 'ID002', 'visit_card': 'VC002', 'address': '上海'})

        patients = data_adapter.load_patients(self.temp_csv)
        assert len(patients) == 2
        assert patients[0].patient_id == "P001"
        assert patients[1].patient_id == "P002"

    def test_load_patients_csv_nonexistent(self):
        """测试加载不存在的文件"""
        try:
            data_adapter.load_patients("nonexistent.csv")
            assert False, "应该抛出 FileNotFoundError"
        except FileNotFoundError:
            pass


class TestLoadPatientsJSON:
    """测试 JSON 格式加载患者数据"""

    def setup_method(self):
        self.temp_dir = tempfile.mkdtemp()
        self.temp_json = os.path.join(self.temp_dir, "patients.json")

    def teardown_method(self):
        if os.path.exists(self.temp_dir):
            shutil.rmtree(self.temp_dir)
        data_adapter.reset_field_mapping()

    def test_load_patients_json_basic(self):
        """测试基本 JSON 加载"""
        data = [
            {
                "patient_id": "P001",
                "name": "张三",
                "id_card": "110101199001011234",
                "visit_card": "VC001",
                "address": "北京市朝阳区"
            }
        ]
        with open(self.temp_json, 'w', encoding='utf-8') as f:
            json.dump(data, f)

        patients = data_adapter.load_patients(self.temp_json)
        assert len(patients) == 1
        assert patients[0].patient_id == "P001"
        assert patients[0].name == "张三"


class TestLoadVisitsCSV:
    """测试 CSV 格式加载就诊数据"""

    def setup_method(self):
        self.temp_dir = tempfile.mkdtemp()
        self.temp_csv = os.path.join(self.temp_dir, "visits.csv")

    def teardown_method(self):
        if os.path.exists(self.temp_dir):
            shutil.rmtree(self.temp_dir)
        data_adapter.reset_field_mapping()

    def test_load_visits_csv_basic(self):
        """测试基本 CSV 加载"""
        with open(self.temp_csv, 'w', encoding='utf-8', newline='') as f:
            writer = csv.DictWriter(f, fieldnames=['visit_id', 'patient_id', 'visit_date', 'dept', 'visit_type'])
            writer.writeheader()
            writer.writerow({
                'visit_id': 'V001',
                'patient_id': 'P001',
                'visit_date': '2024-01-01',
                'dept': '内科',
                'visit_type': '门诊'
            })

        visits = data_adapter.load_visits(self.temp_csv)
        assert len(visits) == 1
        assert visits[0].visit_id == "V001"
        assert visits[0].patient_id == "P001"
        assert visits[0].dept == "内科"


class TestLoadVisitsJSON:
    """测试 JSON 格式加载就诊数据"""

    def setup_method(self):
        self.temp_dir = tempfile.mkdtemp()
        self.temp_json = os.path.join(self.temp_dir, "visits.json")

    def teardown_method(self):
        if os.path.exists(self.temp_dir):
            shutil.rmtree(self.temp_dir)
        data_adapter.reset_field_mapping()

    def test_load_visits_json_basic(self):
        """测试基本 JSON 加载"""
        data = [
            {
                "visit_id": "V001",
                "patient_id": "P001",
                "visit_date": "2024-01-01",
                "dept": "内科",
                "visit_type": "门诊"
            }
        ]
        with open(self.temp_json, 'w', encoding='utf-8') as f:
            json.dump(data, f)

        visits = data_adapter.load_visits(self.temp_json)
        assert len(visits) == 1
        assert visits[0].visit_id == "V001"


class TestExportToGraphJSON:
    """测试导出为图 JSON 格式"""

    def setup_method(self):
        self.temp_dir = tempfile.mkdtemp()

    def teardown_method(self):
        if os.path.exists(self.temp_dir):
            shutil.rmtree(self.temp_dir)

    def test_export_basic(self):
        """测试基本导出功能"""
        patients = [
            data_adapter.PatientRecord(
                patient_id="P001", name="张三", id_card="ID001",
                visit_card="VC001", address="北京市朝阳区"
            ),
            data_adapter.PatientRecord(
                patient_id="P002", name="李四", id_card="ID002",
                visit_card="VC002", address="上海市浦东新区"
            )
        ]
        visits = [
            data_adapter.VisitRecord(
                visit_id="V001", patient_id="P001",
                visit_date="2024-01-01", dept="内科", visit_type="门诊"
            ),
            data_adapter.VisitRecord(
                visit_id="V002", patient_id="P002",
                visit_date="2024-01-02", dept="外科", visit_type="门诊"
            )
        ]

        output_path = os.path.join(self.temp_dir, "graph.json")
        data_adapter.export_to_graph_json(patients, visits, output_path)

        assert os.path.exists(output_path)

        with open(output_path, 'r', encoding='utf-8') as f:
            graph_data = json.load(f)

        assert "nodes" in graph_data
        assert "edges" in graph_data
        assert "metadata" in graph_data
        assert len(graph_data["nodes"]) == 4  # 2 patients + 2 visits
        assert graph_data["metadata"]["patient_count"] == 2
        assert graph_data["metadata"]["visit_count"] == 2

    def test_export_suspicious_edges(self):
        """测试导出可疑边（共用就诊卡）"""
        patients = [
            data_adapter.PatientRecord(
                patient_id="P001", name="张三", id_card="ID001",
                visit_card="VC001", address="北京市朝阳区"
            ),
            data_adapter.PatientRecord(
                patient_id="P002", name="李四", id_card="ID002",
                visit_card="VC001", address="上海市浦东新区"  # Same visit card
            )
        ]
        visits = [
            data_adapter.VisitRecord(
                visit_id="V001", patient_id="P001",
                visit_date="2024-01-01", dept="内科", visit_type="门诊"
            )
        ]

        output_path = os.path.join(self.temp_dir, "graph.json")
        data_adapter.export_to_graph_json(patients, visits, output_path)

        with open(output_path, 'r', encoding='utf-8') as f:
            graph_data = json.load(f)

        # Should have patient-visit edges (1) + suspicious patient-patient edge (1) = 2 edges
        assert len(graph_data["edges"]) == 2

        # Find the suspicious edge
        suspicious_edges = [e for e in graph_data["edges"] if e["type"] == "shared_visit_card"]
        assert len(suspicious_edges) == 1
        assert suspicious_edges[0]["source"] in ["P001", "P002"]
        assert suspicious_edges[0]["target"] in ["P001", "P002"]


class TestFieldMapping:
    """测试字段映射功能"""

    def setup_method(self):
        self.temp_dir = tempfile.mkdtemp()

    def teardown_method(self):
        if os.path.exists(self.temp_dir):
            shutil.rmtree(self.temp_dir)
        data_adapter.reset_field_mapping()

    def test_load_field_mapping(self):
        """测试加载字段映射配置"""
        mapping_file = os.path.join(self.temp_dir, "mapping.yaml")
        with open(mapping_file, 'w', encoding='utf-8') as f:
            f.write("""
patient_mapping:
  patient_id: 编号
  name: 姓名
  id_card: 身份证号
  visit_card: 就诊卡号
  address: 地址
visit_mapping:
  visit_id: 就诊编号
  patient_id: 患者编号
  visit_date: 就诊日期
  dept: 科室
""")

        result = data_adapter.load_field_mapping(mapping_file)
        assert result == True

        patient_mapping, visit_mapping = data_adapter.get_field_mapping()
        assert patient_mapping['patient_id'] == '编号'
        assert patient_mapping['name'] == '姓名'
        assert visit_mapping['visit_id'] == '就诊编号'

    def test_load_field_mapping_nonexistent(self):
        """测试加载不存在的映射文件"""
        result = data_adapter.load_field_mapping("nonexistent.yaml")
        assert result == False

    def test_reset_field_mapping(self):
        """测试重置字段映射"""
        # 先加载自定义映射
        mapping_file = os.path.join(self.temp_dir, "mapping.yaml")
        with open(mapping_file, 'w', encoding='utf-8') as f:
            f.write("""
patient_mapping:
  patient_id: 编号
""")

        data_adapter.load_field_mapping(mapping_file)
        data_adapter.reset_field_mapping()

        patient_mapping, _ = data_adapter.get_field_mapping()
        assert patient_mapping['patient_id'] == 'patient_id'  # Back to default


class TestLoadGraphJSON:
    """测试加载图 JSON"""

    def setup_method(self):
        self.temp_dir = tempfile.mkdtemp()
        self.temp_json = os.path.join(self.temp_dir, "graph.json")

    def teardown_method(self):
        if os.path.exists(self.temp_dir):
            shutil.rmtree(self.temp_dir)

    def test_load_graph_json(self):
        """测试加载图 JSON"""
        graph_data = {
            "nodes": [
                {"id": "P001", "type": "patient", "name": "张三"}
            ],
            "edges": [
                {"source": "P001", "target": "V001", "type": "patient_visit"}
            ],
            "metadata": {
                "patient_count": 1,
                "visit_count": 1,
                "edge_count": 1
            }
        }

        with open(self.temp_json, 'w', encoding='utf-8') as f:
            json.dump(graph_data, f)

        loaded = data_adapter.load_graph_json(self.temp_json)
        assert loaded["metadata"]["patient_count"] == 1
        assert len(loaded["nodes"]) == 1
        assert len(loaded["edges"]) == 1


if __name__ == '__main__':
    import pytest
    pytest.main([__file__, '-v'])