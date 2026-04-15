#!/usr/bin/env python3
"""
MPI Ring Detector CLI - Python command-line interface for patient identity ring detection
调用 Golang 引擎 API 执行检测、生成报告、导出结果
"""

import os
import sys
import json
import socket
import subprocess
import click
import requests
from pathlib import Path
from typing import Optional, Dict, Any, List

# 添加 src 目录到路径以便导入 data_adapter
# 使用 mpi_ring 包的位置来计算 src 路径
_mpi_ring_dir = os.path.dirname(os.path.abspath(__file__))
_project_root = os.path.dirname(_mpi_ring_dir)
_src_dir = os.path.join(_project_root, 'src')
if _src_dir not in sys.path:
    sys.path.insert(0, _src_dir)

from src.data.data_adapter import load_patients, load_visits, export_to_graph_json


DEFAULT_ENGINE_URL = "http://localhost:8080"
DEFAULT_THRESHOLD = 10.0


class EngineClient:
    """Golang 引擎 API 客户端"""

    def __init__(self, base_url: str = DEFAULT_ENGINE_URL):
        self.base_url = base_url.rstrip('/')
        self.timeout = 30

    def health_check(self) -> bool:
        """检查引擎是否运行"""
        try:
            resp = requests.get(f"{self.base_url}/health", timeout=5)
            return resp.status_code == 200
        except requests.exceptions.RequestException:
            return False

    def upload_graph(self, graph_json_path: str) -> Dict[str, Any]:
        """
        上传图数据到引擎

        Args:
            graph_json_path: 图 JSON 文件路径

        Returns:
            上传结果
        """
        with open(graph_json_path, 'r', encoding='utf-8') as f:
            graph_data = json.load(f)

        resp = requests.post(
            f"{self.base_url}/api/graph/upload",
            json={"graph_json": json.dumps(graph_data).encode('utf-8')},
            headers={"Content-Type": "application/json"},
            timeout=self.timeout
        )
        resp.raise_for_status()
        return resp.json()

    def detect(self, threshold: float = DEFAULT_THRESHOLD) -> Dict[str, Any]:
        """
        触发社区检测

        Args:
            threshold: 异常评分阈值

        Returns:
            检测结果
        """
        resp = requests.post(
            f"{self.base_url}/api/detect",
            json={"threshold": threshold},
            headers={"Content-Type": "application/json"},
            timeout=self.timeout
        )
        resp.raise_for_status()
        return resp.json()

    def get_communities(self) -> Dict[str, Any]:
        """获取社区列表"""
        resp = requests.get(f"{self.base_url}/api/communities", timeout=self.timeout)
        resp.raise_for_status()
        return resp.json()

    def get_community_detail(self, community_id: int) -> Dict[str, Any]:
        """获取社区详情"""
        resp = requests.get(
            f"{self.base_url}/api/community/{community_id}",
            timeout=self.timeout
        )
        resp.raise_for_status()
        return resp.json()

    def get_stats(self) -> Dict[str, Any]:
        """获取图统计信息"""
        resp = requests.get(f"{self.base_url}/api/stats", timeout=self.timeout)
        resp.raise_for_status()
        return resp.json()

    def get_impact(self, format: Optional[str] = None) -> Dict[str, Any]:
        """获取影响范围报告"""
        params = {}
        if format:
            params["format"] = format

        resp = requests.get(
            f"{self.base_url}/api/impact",
            params=params,
            timeout=self.timeout
        )
        resp.raise_for_status()
        if format == "csv":
            return {"csv_data": resp.text}
        return resp.json()


def find_available_port(start_port: int = 8080, max_attempts: int = 100) -> Optional[int]:
    """查找可用端口"""
    import socket
    for port in range(start_port, start_port + max_attempts):
        try:
            sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            sock.bind(('localhost', port))
            sock.close()
            return port
        except OSError:
            continue
    return None


def start_engine_if_needed(engine_path: str = "./mpi-ring-detect") -> Optional[subprocess.Popen]:
    """
    尝试自动启动 Golang 引擎（如果未运行）

    Returns:
        进程对象，如果成功启动
    """
    import subprocess
    import socket

    # 先检查是否已运行
    client = EngineClient()
    if client.health_check():
        return None

    # 查找可用端口
    port = find_available_port()
    if not port:
        click.echo("错误: 无法找到可用端口启动引擎", err=True)
        return None

    # 尝试启动引擎
    if os.path.exists(engine_path):
        try:
            proc = subprocess.Popen(
                [engine_path, "--port", str(port)],
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE
            )
            # 等待引擎启动
            import time
            for _ in range(10):
                time.sleep(0.5)
                if client.health_check():
                    return proc
            proc.terminate()
        except Exception as e:
            click.echo(f"警告: 自动启动引擎失败: {e}", err=True)

    return None


@click.group()
@click.version_option(version="1.0.0")
def cli():
    """
    MPI Ring Detector - 患者身份串线社区检测工具

    用于检测「应该独立却通过高危行为关联在一起」的可疑患者群，
    量化受影响病历/计费记录范围，输出给信息科和医保办。
    """
    pass


@cli.command()
@click.option('--patients', '-p', required=True, type=click.Path(exists=True),
              help='患者数据文件路径 (CSV 或 JSON)')
@click.option('--visits', '-v', required=True, type=click.Path(exists=True),
              help='就诊数据文件路径 (CSV 或 JSON)')
@click.option('--output', '-o', required=True, type=click.Path(),
              help='输出目录路径')
@click.option('--threshold', '-t', type=float, default=DEFAULT_THRESHOLD,
              help=f'异常评分阈值 (默认: {DEFAULT_THRESHOLD})')
@click.option('--engine-url', '-e', type=str, default=DEFAULT_ENGINE_URL,
              help=f'Golang 引擎 API 地址 (默认: {DEFAULT_ENGINE_URL})')
@click.option('--auto-start', is_flag=True,
              help='如果引擎未运行，自动尝试启动')
@click.option('--verbose', '-v', is_flag=True,
              help='显示详细输出')
def detect(patients: str, visits: str, output: str, threshold: float,
           engine_url: str, auto_start: bool, verbose: bool):
    """
    执行患者身份串线检测

    示例:
      mpi-ring detect -p patients.csv -v visits.csv -o results/
    """
    if verbose:
        click.echo(f"[INFO] 患者数据: {patients}")
        click.echo(f"[INFO] 就诊数据: {visits}")
        click.echo(f"[INFO] 输出目录: {output}")
        click.echo(f"[INFO] 异常阈值: {threshold}")
        click.echo(f"[INFO] 引擎地址: {engine_url}")

    # 创建输出目录
    output_path = Path(output)
    output_path.mkdir(parents=True, exist_ok=True)

    # 初始化引擎客户端
    client = EngineClient(engine_url)

    # 检查引擎状态
    if not client.health_check():
        if auto_start:
            click.echo("[INFO] 引擎未运行，尝试自动启动...")
            proc = start_engine_if_needed()
            if proc:
                click.echo("[INFO] 引擎已启动")
            else:
                click.echo("错误: 无法连接到引擎，请手动启动后重试", err=True)
                click.echo(f"提示: 运行 {output_path.parent}/mpi-ring-detect --port 8080", err=True)
                sys.exit(1)
        else:
            click.echo("错误: 无法连接到引擎", err=True)
            click.echo(f"提示: 请确保 Golang 引擎运行于 {engine_url}", err=True)
            click.echo(f"提示: 或使用 --auto-start 参数自动启动引擎", err=True)
            sys.exit(1)

    try:
        # 加载数据
        if verbose:
            click.echo("[INFO] 加载患者数据...")

        patient_records = load_patients(patients)
        visit_records = load_visits(visits)

        click.echo(f"[INFO] 加载了 {len(patient_records)} 条患者记录, {len(visit_records)} 条就诊记录")

        # 转换为图格式并导出
        graph_json_path = output_path / "graph.json"
        if verbose:
            click.echo("[INFO] 转换数据为图格式...")

        export_to_graph_json(patient_records, visit_records, str(graph_json_path))
        click.echo(f"[INFO] 图数据已保存: {graph_json_path}")

        # 上传图数据到引擎
        if verbose:
            click.echo("[INFO] 上传图数据到引擎...")

        upload_result = client.upload_graph(str(graph_json_path))
        if verbose:
            click.echo(f"[INFO] 上传成功: {upload_result}")

        # 执行检测
        if verbose:
            click.echo("[INFO] 执行社区检测...")

        click.echo(f"[INFO] 检测阈值: {threshold}")
        detect_result = client.detect(threshold)

        # 保存检测结果
        result_path = output_path / "detection_result.json"
        with open(result_path, 'w', encoding='utf-8') as f:
            json.dump(detect_result, f, ensure_ascii=False, indent=2)

        # 获取社区列表
        communities_result = client.get_communities()

        # 保存社区列表
        communities_path = output_path / "communities.json"
        with open(communities_path, 'w', encoding='utf-8') as f:
            json.dump(communities_result, f, ensure_ascii=False, indent=2)

        # 获取统计信息
        stats = client.get_stats()
        stats_path = output_path / "stats.json"
        with open(stats_path, 'w', encoding='utf-8') as f:
            json.dump(stats, f, ensure_ascii=False, indent=2)

        # 输出摘要
        click.echo("\n" + "=" * 60)
        click.echo("检测完成!")
        click.echo("=" * 60)
        click.echo(f"  图规模: {stats.get('patient_count', 0)} 患者, {stats.get('visit_count', 0)} 就诊, {stats.get('edge_count', 0)} 边")
        click.echo(f"  可疑社区: {communities_result.get('total', 0)} 个")

        if detect_result.get('total_communities', 0) > 0:
            click.echo(f"  高危社区: {detect_result.get('total_communities', 0)} 个 (评分 >= {threshold})")

        click.echo(f"\n结果已保存到: {output_path}/")
        click.echo("  - graph.json: 图数据")
        click.echo("  - detection_result.json: 检测结果")
        click.echo("  - communities.json: 社区列表")
        click.echo("  - stats.json: 统计信息")

    except requests.exceptions.RequestException as e:
        click.echo(f"错误: 无法连接到引擎: {e}", err=True)
        sys.exit(1)
    except Exception as e:
        click.echo(f"错误: {e}", err=True)
        if verbose:
            import traceback
            traceback.print_exc()
        sys.exit(1)


@cli.command()
@click.option('--input', '-i', required=True, type=click.Path(exists=True),
              help='检测结果文件路径 (communities.json)')
@click.option('--output', '-o', type=click.Path(),
              help='报告输出路径 (默认: 打印到控制台)')
@click.option('--format', '-f', type=click.Choice(['text', 'json']), default='text',
              help='报告格式')
@click.option('--engine-url', '-e', type=str, default=DEFAULT_ENGINE_URL,
              help=f'Golang 引擎 API 地址')
@click.option('--limit', '-l', type=int, default=10,
              help='显示的社区数量上限')
def report(input: str, output: str, format: str, engine_url: str, limit: int):
    """
    基于检测结果生成彩色报告

    示例:
      mpi-ring report -i results/communities.json
      mpi-ring report -i results/communities.json -o report.txt
    """
    # 加载社区数据
    with open(input, 'r', encoding='utf-8') as f:
        communities_data = json.load(f)

    communities = communities_data.get('communities', [])

    if not communities:
        click.echo("未发现可疑社区")
        return

    # 按评分排序
    sorted_communities = sorted(communities, key=lambda x: x.get('score', 0), reverse=True)
    top_communities = sorted_communities[:limit]

    # 生成报告
    lines = []
    lines.append("=" * 80)
    lines.append("患者身份串线检测报告")
    lines.append("=" * 80)
    lines.append(f"检测时间: {__import__('datetime').datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    lines.append(f"可疑社区总数: {communities_data.get('total', 0)}")
    lines.append(f"显示前 {len(top_communities)} 个高危社区")
    lines.append("")

    # 表头
    lines.append(f"{'排名':<6}{'社区ID':<10}{'患者数':<10}{'就诊数':<10}{'异常评分':<12}{'高危边数':<10}{'模式类型'}")
    lines.append("-" * 80)

    # 社区列表
    for idx, comm in enumerate(top_communities, 1):
        pattern_types = ', '.join(comm.get('pattern_types', [])[:3]) if comm.get('pattern_types') else 'N/A'
        lines.append(
            f"{idx:<6}"
            f"{comm.get('community_id', 0):<10}"
            f"{comm.get('patient_count', 0):<10}"
            f"{comm.get('visit_count', 0):<10}"
            f"{comm.get('score', 0):<12.2f}"
            f"{comm.get('high_risk_edges', 0):<10}"
            f"{pattern_types}"
        )

    lines.append("-" * 80)
    lines.append("")

    # 模式类型统计
    pattern_stats: Dict[str, int] = {}
    for comm in communities:
        for pt in comm.get('pattern_types', []):
            pattern_stats[pt] = pattern_stats.get(pt, 0) + 1

    lines.append("异常模式类型分布:")
    for pt, count in sorted(pattern_stats.items(), key=lambda x: x[1], reverse=True):
        lines.append(f"  - {pt}: {count} 个社区")

    lines.append("")
    lines.append("=" * 80)
    lines.append("报告结束")
    lines.append("=" * 80)

    report_text = '\n'.join(lines)

    # 输出报告
    if output:
        output_path = Path(output)
        output_path.parent.mkdir(parents=True, exist_ok=True)
        with open(output_path, 'w', encoding='utf-8') as f:
            f.write(report_text)
        click.echo(f"报告已保存: {output}")
    else:
        # 使用 Rich 库进行彩色输出（如果可用）
        try:
            from rich.console import Console
            from rich.table import Table
            from rich.panel import Panel
            from rich import box

            console = Console()

            # 打印标题面板
            console.print(Panel(
                "[bold cyan]患者身份串线检测报告[/bold cyan]",
                border_style="cyan"
            ))

            # 打印统计信息
            console.print(f"\n[yellow]可疑社区总数:[/yellow] {communities_data.get('total', 0)}")
            console.print(f"[yellow]显示前 {len(top_communities)} 个高危社区[/yellow]\n")

            # 创建表格
            table = Table(show_header=True, header_style="bold magenta", box=box.ROUNDED)
            table.add_column("排名", style="cyan", width=6)
            table.add_column("社区ID", width=10)
            table.add_column("患者数", justify="right", width=10)
            table.add_column("就诊数", justify="right", width=10)
            table.add_column("异常评分", justify="right", width=12)
            table.add_column("高危边数", justify="right", width=10)
            table.add_column("模式类型", width=30)

            for idx, comm in enumerate(top_communities, 1):
                pattern_types = ', '.join(comm.get('pattern_types', [])[:2]) if comm.get('pattern_types') else 'N/A'
                score = comm.get('score', 0)
                score_color = "red" if score >= 50 else "yellow" if score >= 20 else "green"

                table.add_row(
                    str(idx),
                    str(comm.get('community_id', 0)),
                    str(comm.get('patient_count', 0)),
                    str(comm.get('visit_count', 0)),
                    f"[{score_color}]{score:.2f}[/{score_color}]",
                    str(comm.get('high_risk_edges', 0)),
                    pattern_types
                )

            console.print(table)

            # 打印模式类型统计
            console.print("\n[bold]异常模式类型分布:[/bold]")
            for pt, count in sorted(pattern_stats.items(), key=lambda x: x[1], reverse=True):
                console.print(f"  [red]●[/red] {pt}: [yellow]{count}[/yellow] 个社区")

        except ImportError:
            # 如果 Rich 不可用，使用纯文本输出
            click.echo(report_text)


@cli.command()
@click.option('--input', '-i', required=True, type=click.Path(exists=True),
              help='检测结果文件路径 (communities.json)')
@click.option('--output', '-o', required=True, type=click.Path(),
              help='输出文件路径')
@click.option('--format', '-f', type=click.Choice(['json', 'csv']), default='json',
              help='导出格式')
@click.option('--engine-url', '-e', type=str, default=DEFAULT_ENGINE_URL,
              help=f'Golang 引擎 API 地址')
def export(input: str, output: str, format: str, engine_url: str):
    """
    导出检测结果为 JSON 或 CSV 格式

    示例:
      mpi-ring export -i results/communities.json -o results/export.csv --format csv
    """
    client = EngineClient(engine_url)

    if format == 'json':
        # 直接读取并转换 JSON
        with open(input, 'r', encoding='utf-8') as f:
            data = json.load(f)

        with open(output, 'w', encoding='utf-8') as f:
            json.dump(data, f, ensure_ascii=False, indent=2)

        click.echo(f"已导出 JSON: {output}")

    elif format == 'csv':
        # 通过 API 获取 CSV 格式
        try:
            result = client.get_impact(format='csv')
            csv_data = result.get('csv_data', '')

            output_path = Path(output)
            output_path.parent.mkdir(parents=True, exist_ok=True)

            with open(output_path, 'w', encoding='utf-8') as f:
                f.write(csv_data)

            click.echo(f"已导出 CSV: {output}")
        except Exception as e:
            click.echo(f"错误: 无法获取 CSV 数据: {e}", err=True)
            sys.exit(1)


@cli.command()
@click.option('--engine-url', '-e', type=str, default=DEFAULT_ENGINE_URL,
              help=f'Golang 引擎 API 地址')
def status(engine_url: str):
    """
    检查引擎状态

    示例:
      mpi-ring status
    """
    client = EngineClient(engine_url)

    if client.health_check():
        click.echo(click.style("✓ 引擎运行中", fg="green"))
        try:
            stats = client.get_stats()
            click.echo(f"  患者数: {stats.get('patient_count', 0)}")
            click.echo(f"  就诊数: {stats.get('visit_count', 0)}")
            click.echo(f"  边数: {stats.get('edge_count', 0)}")
        except:
            pass
    else:
        click.echo(click.style("✗ 引擎未运行", fg="red"))
        click.echo(f"提示: 请启动引擎服务 (默认地址: {engine_url})")


if __name__ == '__main__':
    cli()
