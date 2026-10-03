#!/usr/bin/env python3
"""Compare complete-month GitHub Actions billing usage with a baseline."""

from __future__ import annotations

import argparse
import json
import re
from collections import defaultdict
from pathlib import Path
from typing import Any

PERIOD_RE = re.compile(r"^20\d{2}-(0[1-9]|1[0-2])$")


def validate_period(period: str) -> None:
    if not PERIOD_RE.fullmatch(period):
        raise ValueError(f"invalid period {period!r}; expected YYYY-MM")


def number(item: dict[str, Any], *names: str) -> float:
    for name in names:
        if name in item and item[name] is not None:
            value = item[name]
            if isinstance(value, bool) or not isinstance(value, (int, float)):
                raise ValueError(f"{name} must be numeric")
            return float(value)
    return 0.0


def summarize(payload: dict[str, Any], repository: str) -> dict[str, Any]:
    items = payload.get("usageItems")
    if not isinstance(items, list):
        raise ValueError("billing response has no usageItems list")

    short_repository = repository.rsplit("/", 1)[-1]
    selected: list[dict[str, Any]] = []
    for item in items:
        if not isinstance(item, dict):
            continue
        if str(item.get("product", "")).casefold() != "actions":
            continue
        item_repository = item.get("repositoryName")
        if item_repository and item_repository not in {repository, short_repository}:
            continue
        selected.append(item)

    if not selected:
        raise ValueError(f"no Actions billing rows found for {repository}")

    skus: dict[str, dict[str, float]] = defaultdict(
        lambda: {"quantity": 0.0, "gross_amount": 0.0, "discount_amount": 0.0, "net_amount": 0.0}
    )
    for item in selected:
        sku = str(item.get("sku") or "unknown")
        skus[sku]["quantity"] += number(item, "quantity", "grossQuantity")
        skus[sku]["gross_amount"] += number(item, "grossAmount")
        skus[sku]["discount_amount"] += number(item, "discountAmount")
        skus[sku]["net_amount"] += number(item, "netAmount")

    totals = {key: sum(values[key] for values in skus.values()) for key in next(iter(skus.values()))}
    return {"row_count": len(selected), "totals": totals, "skus": dict(sorted(skus.items()))}


def build_report(
    baseline_payload: dict[str, Any],
    current_payload: dict[str, Any],
    config: dict[str, Any],
    current_period: str,
) -> dict[str, Any]:
    baseline_period = str(config["baseline_period"])
    validate_period(baseline_period)
    validate_period(current_period)
    repository = str(config["repository"])
    baseline = summarize(baseline_payload, repository)
    current = summarize(current_payload, repository)
    baseline_gross = baseline["totals"]["gross_amount"]
    current_gross = current["totals"]["gross_amount"]
    delta = current_gross - baseline_gross
    percent = None if baseline_gross == 0 else delta / baseline_gross * 100
    percent_threshold = float(config["review_threshold_percent"])
    usd_threshold = float(config["review_threshold_usd"])
    review_required = delta > usd_threshold and (percent is None or percent > percent_threshold)
    return {
        "schema_version": 1,
        "organization": config["organization"],
        "repository": repository,
        "baseline_period": baseline_period,
        "current_period": current_period,
        "baseline": baseline,
        "current": current,
        "variance": {"gross_amount": delta, "gross_percent": percent},
        "thresholds": {"percent": percent_threshold, "usd": usd_threshold},
        "review_required": review_required,
    }


def money(value: float) -> str:
    return f"${value:.3f}"


def markdown(report: dict[str, Any]) -> str:
    baseline = report["baseline"]["totals"]
    current = report["current"]["totals"]
    variance = report["variance"]
    percent = "n/a" if variance["gross_percent"] is None else f'{variance["gross_percent"]:.2f}%'
    lines = [
        f'# GitHub Actions cost: {report["current_period"]} vs {report["baseline_period"]}',
        "",
        f'**Review required:** {"YES" if report["review_required"] else "no"}',
        "",
        "| Metric | Baseline | Current |",
        "|---|---:|---:|",
        f'| Gross amount | {money(baseline["gross_amount"])} | {money(current["gross_amount"])} |',
        f'| Net amount | {money(baseline["net_amount"])} | {money(current["net_amount"])} |',
        f'| Billed quantity | {baseline["quantity"]:.3f} | {current["quantity"]:.3f} |',
        "",
        f'Gross variance: **{money(variance["gross_amount"])} ({percent})**.',
        "",
        "| SKU | Baseline gross | Current gross |",
        "|---|---:|---:|",
    ]
    skus = sorted(set(report["baseline"]["skus"]) | set(report["current"]["skus"]))
    for sku in skus:
        before = report["baseline"]["skus"].get(sku, {}).get("gross_amount", 0.0)
        after = report["current"]["skus"].get(sku, {}).get("gross_amount", 0.0)
        lines.append(f"| {sku} | {money(before)} | {money(after)} |")
    return "\n".join(lines) + "\n"


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--baseline-json", type=Path, required=True)
    parser.add_argument("--current-json", type=Path, required=True)
    parser.add_argument("--config", type=Path, required=True)
    parser.add_argument("--current-period", required=True)
    parser.add_argument("--output-json", type=Path, required=True)
    parser.add_argument("--output-markdown", type=Path, required=True)
    args = parser.parse_args()
    load = lambda path: json.loads(path.read_text(encoding="utf-8"))
    report = build_report(load(args.baseline_json), load(args.current_json), load(args.config), args.current_period)
    args.output_json.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    args.output_markdown.write_text(markdown(report), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

