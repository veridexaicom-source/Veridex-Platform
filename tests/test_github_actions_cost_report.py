import importlib.util
from pathlib import Path

import pytest


MODULE_PATH = Path(__file__).parents[1] / "scripts" / "github-actions-cost-report.py"
SPEC = importlib.util.spec_from_file_location("actions_cost_report", MODULE_PATH)
assert SPEC and SPEC.loader
REPORT = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(REPORT)


def payload(gross, *, product="Actions", repository="Veridex-Platform", sku="Actions Linux"):
    return {
        "usageItems": [
            {
                "product": product,
                "repositoryName": repository,
                "sku": sku,
                "quantity": gross * 10,
                "grossAmount": gross,
                "discountAmount": gross / 2,
                "netAmount": gross / 2,
            }
        ]
    }


def config(percent=10, usd=5):
    return {
        "baseline_period": "2026-10",
        "organization": "veridexaicom-source",
        "repository": "veridexaicom-source/Veridex-Platform",
        "review_threshold_percent": percent,
        "review_threshold_usd": usd,
    }


def test_within_threshold_needs_no_review():
    report = REPORT.build_report(payload(100), payload(109), config(), "2026-11")
    assert report["review_required"] is False
    assert report["variance"]["gross_amount"] == 9


def test_both_percentage_and_absolute_thresholds_are_required():
    assert REPORT.build_report(payload(100), payload(111), config(), "2026-11")["review_required"] is True
    assert REPORT.build_report(payload(10), payload(12), config(), "2026-11")["review_required"] is False


def test_zero_baseline_uses_absolute_threshold():
    assert REPORT.build_report(payload(0), payload(6), config(), "2026-11")["review_required"] is True


def test_product_and_repository_are_filtered():
    source = payload(4)
    source["usageItems"] += payload(99, product="Packages")["usageItems"]
    source["usageItems"] += payload(88, repository="another-repo")["usageItems"]
    assert REPORT.summarize(source, "veridexaicom-source/Veridex-Platform")["totals"]["gross_amount"] == 4


def test_missing_actions_rows_fails_closed():
    with pytest.raises(ValueError, match="no Actions billing rows"):
        REPORT.summarize(payload(1, product="Packages"), "veridexaicom-source/Veridex-Platform")


def test_invalid_period_fails():
    with pytest.raises(ValueError, match="invalid period"):
        REPORT.build_report(payload(1), payload(1), config(), "2026-13")

