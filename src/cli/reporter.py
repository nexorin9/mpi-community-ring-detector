#!/usr/bin/env python3
"""
MPI Ring Detector - Rich Report Output Module
提供彩色格式化输出，包含可疑社区列表、异常评分、影响范围摘要
"""

import sys
from datetime import datetime
from typing import List, Dict, Any, Optional

try:
    from rich.console import Console
    from rich.table import Table
    from rich.panel import Panel
    from rich.box import box
    from rich.text import Text
    from rich.progress import Progress, SpinnerColumn, TextColumn
    RICH_AVAILABLE = True
except ImportError:
    RICH_AVAILABLE = False


# 全局 Console 实例
_console = None


def get_console() -> "Console":
    """获取全局 Console 实例"""
    global _console
    if _console is None:
        _console = Console()
    return _console


def print_detection_header(
    total_patients: int = 0,
    total_visits: int = 0,
    total_edges: int = 0,
    suspicious_communities: int = 0,
    total_communities: int = 0,
    threshold: float = 10.0,
    console: Optional["Console"] = None
) -> None:
    """
    打印检测报告头部信息

    Args:
        total_patients: 总患者数
        total_visits: 总就诊数
        total_edges: 总边数
        suspicious_communities: 可疑社区数
        total_communities: 总社区数
        threshold: 异常评分阈值
        console: Rich Console 实例
    """
    if not RICH_AVAILABLE:
        _print_plain_header(
            total_patients, total_visits, total_edges,
            suspicious_communities, total_communities, threshold
        )
        return

    c = console or get_console()
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')

    # 主标题面板
    c.print(Panel(
        "[bold cyan]患者身份串线检测报告[/bold cyan]",
        border_style="cyan",
        expand=False
    ))

    # 统计信息
    c.print(f"\n[yellow]检测时间:[/yellow] {now}")
    c.print(f"[yellow]异常评分阈值:[/yellow] {threshold}")

    # 规模统计
    c.print("\n[bold]数据规模[/bold]")
    c.print(f"  ● [cyan]患者数:[/cyan] [bold]{total_patients:,}[/bold]")
    c.print(f"  ● [cyan]就诊数:[/cyan] [bold]{total_visits:,}[/bold]")
    c.print(f"  ● [cyan]边数:[/cyan] [bold]{total_edges:,}[/bold]")

    # 社区统计
    c.print("\n[bold]社区检测结果[/bold]")
    c.print(f"  ● [cyan]检测到社区:[/cyan] [bold]{total_communities:,}[/bold] 个")
    c.print(f"  ● [red]可疑社区:[/red] [bold red]{suspicious_communities:,}[/bold red] 个")

    c.print()


def _print_plain_header(
    total_patients: int,
    total_visits: int,
    total_edges: int,
    suspicious_communities: int,
    total_communities: int,
    threshold: float
) -> None:
    """纯文本版本的头部输出"""
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    print("\n" + "=" * 60)
    print("患者身份串线检测报告")
    print("=" * 60)
    print(f"检测时间: {now}")
    print(f"异常评分阈值: {threshold}")
    print(f"\n数据规模:")
    print(f"  患者数: {total_patients:,}")
    print(f"  就诊数: {total_visits:,}")
    print(f"  边数: {total_edges:,}")
    print(f"\n社区检测结果:")
    print(f"  检测到社区: {total_communities:,} 个")
    print(f"  可疑社区: {suspicious_communities:,} 个")
    print()


def print_suspicious_communities_table(
    communities: List[Dict[str, Any]],
    scores: List[float],
    limit: int = 10,
    console: Optional["Console"] = None
) -> None:
    """
    用 Rich Table 打印可疑社区排名

    Args:
        communities: 社区列表
        scores: 对应的异常评分列表
        limit: 显示的数量上限
        console: Rich Console 实例
    """
    if not communities:
        _print_no_communities()
        return

    if not RICH_AVAILABLE:
        _print_plain_communities_table(communities, limit)
        return

    c = console or get_console()

    # 按评分排序
    sorted_data = sorted(
        zip(communities, scores),
        key=lambda x: x[1],
        reverse=True
    )
    top_data = sorted_data[:limit]

    if not top_data:
        _print_no_communities()
        return

    c.print("[bold]可疑社区排名 (Top {limit})[/bold]".format(limit=len(top_data)))

    # 创建表格
    table = Table(
        show_header=True,
        header_style="bold magenta",
        box=box.ROUNDED,
        show_lines=True
    )
    table.add_column("排名", style="cyan", width=6, justify="center")
    table.add_column("社区ID", width=12, justify="center")
    table.add_column("患者数", justify="right", width=10)
    table.add_column("就诊数", justify="right", width=10)
    table.add_column("异常评分", justify="right", width=12)
    table.add_column("高危边数", justify="right", width=10)
    table.add_column("模式类型", width=30)

    for idx, (comm, score) in enumerate(top_data, 1):
        # 根据评分选择颜色
        if score >= 50:
            score_color = "[bold red]"
        elif score >= 20:
            score_color = "[yellow]"
        else:
            score_color = "[green]"

        pattern_types = ', '.join(comm.get('pattern_types', [])[:2]) if comm.get('pattern_types') else 'N/A'

        table.add_row(
            str(idx),
            str(comm.get('community_id', 'N/A')),
            str(comm.get('patient_count', 0)),
            str(comm.get('visit_count', 0)),
            f"{score_color}{score:.2f}[/{score_color.split('[')[1].split(' ')[0]}]" if score_color != "[green]" else f"[green]{score:.2f}[/green]",
            str(comm.get('high_risk_edges', 0)),
            pattern_types
        )

    c.print(table)
    c.print()


def _print_plain_communities_table(communities: List[Dict[str, Any]], limit: int) -> None:
    """纯文本版本的社区表格"""
    sorted_communities = sorted(communities, key=lambda x: x.get('score', 0), reverse=True)
    top_communities = sorted_communities[:limit]

    print("\n可疑社区排名 (Top {limit})".format(limit=len(top_communities)))
    print("-" * 90)
    print(f"{'排名':<6}{'社区ID':<12}{'患者数':<10}{'就诊数':<10}{'异常评分':<12}{'高危边数':<10}{'模式类型'}")
    print("-" * 90)

    for idx, comm in enumerate(top_communities, 1):
        pattern_types = ', '.join(comm.get('pattern_types', [])[:2]) if comm.get('pattern_types') else 'N/A'
        print(
            f"{idx:<6}"
            f"{comm.get('community_id', 'N/A'):<12}"
            f"{comm.get('patient_count', 0):<10}"
            f"{comm.get('visit_count', 0):<10}"
            f"{comm.get('score', 0):<12.2f}"
            f"{comm.get('high_risk_edges', 0):<10}"
            f"{pattern_types}"
        )
    print()


def _print_no_communities() -> None:
    """打印无社区时的提示"""
    if RICH_AVAILABLE:
        c = get_console()
        c.print("[yellow]未发现可疑社区[/yellow]\n")
    else:
        print("\n未发现可疑社区\n")


def print_community_detail(
    community_id: int,
    patients: List[Dict[str, Any]],
    graph: Optional[Dict[str, Any]] = None,
    impact: Optional[Dict[str, Any]] = None,
    console: Optional["Console"] = None
) -> None:
    """
    打印单个社区的详细信息

    Args:
        community_id: 社区ID
        patients: 社区内的患者列表
        graph: 图结构数据（可选）
        impact: 影响范围数据（可选）
        console: Rich Console 实例
    """
    if not RICH_AVAILABLE:
        _print_plain_community_detail(community_id, patients, impact)
        return

    c = console or get_console()

    # 社区详情面板
    c.print(Panel(
        f"[bold cyan]社区详情 - ID: {community_id}[/bold cyan]",
        border_style="cyan",
        expand=False
    ))

    # 患者列表
    c.print(f"\n[bold yellow]社区内患者列表 ({len(patients)} 人)[/bold yellow]")

    patient_table = Table(
        show_header=True,
        header_style="bold cyan",
        box=box.SIMPLE
    )
    patient_table.add_column("患者ID", width=15)
    patient_table.add_column("姓名", width=10)
    patient_table.add_column("身份证号", width=20)
    patient_table.add_column("就诊卡号", width=15)
    patient_table.add_column("地址", width=25)

    for patient in patients:
        patient_table.add_row(
            str(patient.get('patient_id', 'N/A')),
            patient.get('name', 'N/A'),
            patient.get('id_card', 'N/A'),
            patient.get('visit_card', 'N/A'),
            patient.get('address', 'N/A')[:25]
        )

    c.print(patient_table)

    # 影响范围信息
    if impact:
        c.print("\n[bold yellow]影响范围[/bold yellow]")
        c.print(f"  ● [cyan]受影响就诊数:[/cyan] [bold]{impact.get('affected_visits', 0):,}[/bold]")
        c.print(f"  ● [cyan]涉及科室数:[/cyan] [bold]{impact.get('dept_count', 0):,}[/bold]")
        c.print(f"  ● [cyan]计费总额(模拟):[/cyan] [bold yellow]{impact.get('billing_total', 0):,.2f}[/bold yellow] 元")

    c.print()


def _print_plain_community_detail(
    community_id: int,
    patients: List[Dict[str, Any]],
    impact: Optional[Dict[str, Any]] = None
) -> None:
    """纯文本版本的社区详情"""
    print("\n" + "-" * 60)
    print(f"社区详情 - ID: {community_id}")
    print("-" * 60)
    print(f"\n社区内患者列表 ({len(patients)} 人):")
    print(f"{'患者ID':<15}{'姓名':<10}{'身份证号':<20}{'就诊卡号':<15}{'地址'}")
    print("-" * 60)

    for patient in patients:
        print(
            f"{str(patient.get('patient_id', 'N/A')):<15}"
            f"{patient.get('name', 'N/A'):<10}"
            f"{patient.get('id_card', 'N/A'):<20}"
            f"{patient.get('visit_card', 'N/A'):<15}"
            f"{str(patient.get('address', 'N/A'))[:25]}"
        )

    if impact:
        print(f"\n影响范围:")
        print(f"  受影响就诊数: {impact.get('affected_visits', 0):,}")
        print(f"  涉及科室数: {impact.get('dept_count', 0):,}")
        print(f"  计费总额(模拟): {impact.get('billing_total', 0):,.2f} 元")

    print()


def print_summary_stats(
    stats: Dict[str, Any],
    console: Optional["Console"] = None
) -> None:
    """
    打印统计摘要

    Args:
        stats: 统计信息字典
        console: Rich Console 实例
    """
    if not RICH_AVAILABLE:
        _print_plain_summary_stats(stats)
        return

    c = console or get_console()

    c.print("[bold]图统计信息[/bold]")

    stats_table = Table(
        show_header=False,
        box=box.SIMPLE,
        show_lines=False
    )
    stats_table.add_column("指标", style="cyan", width=20)
    stats_table.add_column("数值", justify="right", style="bold")

    # 基础统计
    stats_table.add_row("患者节点数", f"{stats.get('patient_count', 0):,}")
    stats_table.add_row("就诊节点数", f"{stats.get('visit_count', 0):,}")
    stats_table.add_row("总边数", f"{stats.get('edge_count', 0):,}")
    stats_table.add_row("平均度数", f"{stats.get('avg_degree', 0):.2f}")
    stats_table.add_row("图密度", f"{stats.get('density', 0):.4f}")

    c.print(stats_table)

    # 额外统计（如果有）
    if 'community_count' in stats:
        c.print(f"\n[bold]社区统计[/bold]")
        community_table = Table(show_header=False, box=box.SIMPLE, show_lines=False)
        community_table.add_column("指标", style="cyan", width=20)
        community_table.add_column("数值", justify="right", style="bold")
        community_table.add_row("检测到的社区数", f"{stats.get('community_count', 0):,}")
        community_table.add_row("模块度", f"{stats.get('modularity', 0):.4f}")
        c.print(community_table)

    c.print()


def _print_plain_summary_stats(stats: Dict[str, Any]) -> None:
    """纯文本版本的统计摘要"""
    print("\n图统计信息")
    print("-" * 40)
    print(f"  患者节点数: {stats.get('patient_count', 0):,}")
    print(f"  就诊节点数: {stats.get('visit_count', 0):,}")
    print(f"  总边数: {stats.get('edge_count', 0):,}")
    print(f"  平均度数: {stats.get('avg_degree', 0):.2f}")
    print(f"  图密度: {stats.get('density', 0):.4f}")

    if 'community_count' in stats:
        print(f"\n社区统计:")
        print(f"  检测到的社区数: {stats.get('community_count', 0):,}")
        print(f"  模块度: {stats.get('modularity', 0):.4f}")

    print()


def print_blast_radius_summary(
    impact_reports: List[Dict[str, Any]],
    console: Optional["Console"] = None
) -> None:
    """
    打印影响范围摘要

    Args:
        impact_reports: 影响范围报告列表
        console: Rich Console 实例
    """
    if not impact_reports:
        _print_no_impact()
        return

    if not RICH_AVAILABLE:
        _print_plain_blast_radius(impact_reports)
        return

    c = console or get_console()

    c.print("[bold red]影响范围摘要 (Blast Radius)[/bold red]")

    # 汇总统计
    total_affected_visits = sum(r.get('affected_visits', 0) for r in impact_reports)
    total_dept_count = sum(r.get('dept_count', 0) for r in impact_reports)
    total_billing = sum(r.get('billing_total', 0) for r in impact_reports)

    c.print(f"\n[yellow]汇总:[/yellow]")
    c.print(f"  ● [cyan]可疑社区数:[/cyan] [bold]{len(impact_reports):,}[/bold]")
    c.print(f"  ● [cyan]受影响就诊总数:[/cyan] [bold red]{total_affected_visits:,}[/bold red]")
    c.print(f"  ● [cyan]涉及科室总数:[/cyan] [bold]{total_dept_count:,}[/bold]")
    c.print(f"  ● [cyan]计费总额(模拟):[/cyan] [bold yellow]{total_billing:,.2f}[/bold yellow] 元")

    # 详细表格
    c.print(f"\n[bold]各社区影响范围详情[/bold]")

    impact_table = Table(
        show_header=True,
        header_style="bold magenta",
        box=box.ROUNDED,
        show_lines=True
    )
    impact_table.add_column("社区ID", width=12, justify="center")
    impact_table.add_column("患者ID", width=15, justify="center")
    impact_table.add_column("受影响就诊", justify="right", width=12)
    impact_table.add_column("涉及科室", justify="right", width=10)
    impact_table.add_column("计费总额", justify="right", width=15)
    impact_table.add_column("严重程度", width=15)

    for report in impact_reports:
        patient_id = report.get('patient_id', 'N/A')
        community_id = report.get('community_id', 'N/A')
        affected_visits = report.get('affected_visits', 0)
        dept_count = report.get('dept_count', 0)
        billing = report.get('billing_total', 0)

        # 严重程度评估
        if affected_visits >= 50 or billing >= 50000:
            severity = "[bold red]极高危[/bold red]"
        elif affected_visits >= 20 or billing >= 20000:
            severity = "[yellow]高危[/yellow]"
        else:
            severity = "[green]中危[/green]"

        impact_table.add_row(
            str(community_id),
            str(patient_id),
            f"{affected_visits:,}",
            str(dept_count),
            f"{billing:,.2f}",
            severity
        )

    c.print(impact_table)
    c.print()


def _print_no_impact() -> None:
    """打印无影响范围数据时的提示"""
    if RICH_AVAILABLE:
        c = get_console()
        c.print("[yellow]暂无影响范围数据[/yellow]\n")
    else:
        print("\n暂无影响范围数据\n")


def _print_plain_blast_radius(impact_reports: List[Dict[str, Any]]) -> None:
    """纯文本版本的影响范围摘要"""
    print("\n影响范围摘要 (Blast Radius)")
    print("=" * 60)

    total_affected_visits = sum(r.get('affected_visits', 0) for r in impact_reports)
    total_dept_count = sum(r.get('dept_count', 0) for r in impact_reports)
    total_billing = sum(r.get('billing_total', 0) for r in impact_reports)

    print(f"\n汇总:")
    print(f"  可疑社区数: {len(impact_reports):,}")
    print(f"  受影响就诊总数: {total_affected_visits:,}")
    print(f"  涉及科室总数: {total_dept_count:,}")
    print(f"  计费总额(模拟): {total_billing:,.2f} 元")

    print(f"\n各社区影响范围详情:")
    print("-" * 90)
    print(f"{'社区ID':<12}{'患者ID':<15}{'受影响就诊':<12}{'涉及科室':<10}{'计费总额':<15}{'严重程度'}")
    print("-" * 90)

    for report in impact_reports:
        patient_id = report.get('patient_id', 'N/A')
        community_id = report.get('community_id', 'N/A')
        affected_visits = report.get('affected_visits', 0)
        dept_count = report.get('dept_count', 0)
        billing = report.get('billing_total', 0)

        if affected_visits >= 50 or billing >= 50000:
            severity = "极高危"
        elif affected_visits >= 20 or billing >= 20000:
            severity = "高危"
        else:
            severity = "中危"

        print(
            f"{str(community_id):<12}"
            f"{str(patient_id):<15}"
            f"{affected_visits:<12,}"
            f"{dept_count:<10}"
            f"{billing:<15,.2f}"
            f"{severity}"
        )

    print()


def print_pattern_distribution(
    communities: List[Dict[str, Any]],
    console: Optional["Console"] = None
) -> None:
    """
    打印异常模式类型分布统计

    Args:
        communities: 社区列表
        console: Rich Console 实例
    """
    # 统计模式类型
    pattern_stats: Dict[str, int] = {}
    for comm in communities:
        for pt in comm.get('pattern_types', []):
            pattern_stats[pt] = pattern_stats.get(pt, 0) + 1

    if not pattern_stats:
        return

    if not RICH_AVAILABLE:
        _print_plain_pattern_distribution(pattern_stats)
        return

    c = console or get_console()

    c.print("[bold]异常模式类型分布:[/bold]")

    pattern_table = Table(
        show_header=True,
        header_style="bold cyan",
        box=box.SIMPLE,
        show_lines=False
    )
    pattern_table.add_column("模式类型", width=30)
    pattern_table.add_column("社区数", justify="right", width=10)
    pattern_table.add_column("占比", justify="right", width=10)

    total = sum(pattern_stats.values())

    for pt, count in sorted(pattern_stats.items(), key=lambda x: x[1], reverse=True):
        percentage = (count / total) * 100
        pattern_table.add_row(
            pt,
            f"{count:,}",
            f"{percentage:.1f}%"
        )

    c.print(pattern_table)
    c.print()


def _print_plain_pattern_distribution(pattern_stats: Dict[str, int]) -> None:
    """纯文本版本的模式分布"""
    print("异常模式类型分布:")
    total = sum(pattern_stats.values())

    for pt, count in sorted(pattern_stats.items(), key=lambda x: x[1], reverse=True):
        percentage = (count / total) * 100
        print(f"  ● {pt}: {count:,} 个社区 ({percentage:.1f}%)")

    print()


def print_full_report(
    stats: Dict[str, Any],
    communities: List[Dict[str, Any]],
    scores: List[float],
    impact_reports: Optional[List[Dict[str, Any]]] = None,
    threshold: float = 10.0,
    limit: int = 10,
    console: Optional["Console"] = None
) -> None:
    """
    打印完整检测报告

    Args:
        stats: 图统计信息
        communities: 社区列表
        scores: 异常评分列表
        impact_reports: 影响范围报告列表
        threshold: 异常评分阈值
        limit: 显示的社区数量上限
        console: Rich Console 实例
    """
    c = console or get_console()

    # 过滤出可疑社区（评分 >= 阈值）
    suspicious = [
        (comm, score) for comm, score in zip(communities, scores)
        if score >= threshold
    ]

    # 1. 头部信息
    print_detection_header(
        total_patients=stats.get('patient_count', 0),
        total_visits=stats.get('visit_count', 0),
        total_edges=stats.get('edge_count', 0),
        suspicious_communities=len(suspicious),
        total_communities=len(communities),
        threshold=threshold,
        console=c
    )

    # 2. 图统计
    print_summary_stats(stats, console=c)

    # 3. 可疑社区排名
    if suspicious:
        suspicious_communities = [comm for comm, _ in suspicious]
        suspicious_scores = [score for _, score in suspicious]
        print_suspicious_communities_table(
            suspicious_communities,
            suspicious_scores,
            limit=limit,
            console=c
        )
    else:
        _print_no_communities()

    # 4. 模式分布
    if suspicious_communities:
        print_pattern_distribution(suspicious_communities, console=c)

    # 5. 影响范围
    if impact_reports:
        print_blast_radius_summary(impact_reports, console=c)

    # 6. 结束标记
    if RICH_AVAILABLE:
        c.print("[bold cyan]=" * 60)
        c.print("[bold cyan]报告结束[/bold cyan]")
        c.print("[bold cyan]=" * 60)
    else:
        print("\n" + "=" * 60)
        print("报告结束")
        print("=" * 60)