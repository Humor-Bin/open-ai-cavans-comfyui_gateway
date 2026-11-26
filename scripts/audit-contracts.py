#!/usr/bin/env python3
"""Compare the platform model catalog with Gateway workflow parameters."""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any


def load(path: Path) -> Any:
    with path.open(encoding="utf-8") as stream:
        return json.load(stream)


def ratios(values: list[Any]) -> set[str]:
    result: set[str] = set()
    for value in values:
        result.update(re.findall(r"(?<!\d)\d+:\d+(?!\d)", str(value)))
    return result


def resolutions(values: list[Any]) -> set[str]:
    result: set[str] = set()
    for value in values:
        match = re.search(r"(480|720|1080)p", str(value).lower())
        if match:
            result.add(match.group(1) + "p")
    return result


def gateway_resolutions(item: dict[str, Any]) -> set[str]:
    field = next(
        (item for item in item.get("parameters", []) if item.get("source") == "resolution"),
        None,
    )
    if not field:
        return set()
    result = resolutions(field.get("options") or [])
    if result:
        return result
    for value in (field.get("min"), field.get("max"), field.get("default")):
        if isinstance(value, (int, float)):
            if abs(value - 0.4) < 0.001:
                result.add("480p")
            elif abs(value - 0.9) < 0.001:
                result.add("720p")
            elif abs(value - 2.0) < 0.001:
                result.add("1080p")
    return result


def media_limits(fields: list[dict[str, Any]], source: str) -> tuple[int, int]:
    selected = [field for field in fields if field.get("source") == source]
    return sum(bool(field.get("required")) for field in selected), len(selected)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("platform", type=Path)
    parser.add_argument("gateway", type=Path)
    args = parser.parse_args()

    platform = load(args.platform)
    platform = platform.get("data", platform)
    gateway = load(args.gateway)
    gateway = gateway.get("data", gateway)
    workflows = {item["id"]: item for item in gateway.get("workflows", [])}
    issues: list[str] = []
    checked = 0

    for channel in platform.get("channels", []):
        for model in channel.get("models", []):
            capability = model.get("capability")
            if capability not in {"image", "video", "audio"}:
                continue
            checked += 1
            key = model["modelKey"]
            workflow = workflows.get(key)
            if workflow is None:
                issues.append(f"{key}: missing Gateway workflow")
                continue
            if not workflow.get("compatible"):
                issues.append(f"{key}: Gateway workflow is incompatible")

            fields = workflow.get("parameters") or []
            profile = (model.get("capabilityConfig") or {}).get(capability) or {}
            references = profile.get("references") or {}
            if capability in {"image", "video"}:
                for media in ("image", "video", "audio"):
                    expected = (
                        references.get(f"min{media.title()}s", 0),
                        references.get(f"max{media.title()}s", 0),
                    )
                    actual = media_limits(fields, media)
                    if expected != actual:
                        issues.append(
                            f"{key}: {media} limits platform={expected} gateway={actual}"
                        )
                mask_expected = bool(references.get("maskSupported"))
                mask_actual = any(field.get("source") == "mask" for field in fields)
                if mask_expected != mask_actual:
                    issues.append(
                        f"{key}: mask platform={mask_expected} gateway={mask_actual}"
                    )

            if capability == "video":
                expected_ops = set(profile.get("operations") or [])
                actual_ops = set(workflow.get("operations") or [])
                if expected_ops != actual_ops:
                    issues.append(
                        f"{key}: operations platform={sorted(expected_ops)} gateway={sorted(actual_ops)}"
                    )
                platform_ratios = ratios(
                    list(profile.get("ratios") or [])
                    + list(profile.get("resolutions") or [])
                )
                gateway_ratios = ratios(
                    [
                        option
                        for field in fields
                        if field.get("source") == "aspect_ratio"
                        for option in field.get("options") or []
                    ]
                )
                if platform_ratios and gateway_ratios and not platform_ratios <= gateway_ratios:
                    issues.append(
                        f"{key}: ratios {sorted(platform_ratios)} are not a subset of {sorted(gateway_ratios)}"
                    )
                platform_resolutions = resolutions(profile.get("resolutions") or [])
                gateway_resolution_set = gateway_resolutions(workflow)
                if (
                    platform_resolutions
                    and gateway_resolution_set
                    and not platform_resolutions <= gateway_resolution_set
                ):
                    issues.append(
                        f"{key}: resolutions {sorted(platform_resolutions)} are not a subset of {sorted(gateway_resolution_set)}"
                    )

    report = {
        "checkedMediaModels": checked,
        "gatewayWorkflows": len(workflows),
        "gatewayCompatible": sum(bool(item.get("compatible")) for item in workflows.values()),
        "issues": issues,
    }
    print(json.dumps(report, ensure_ascii=False, indent=2))
    return 1 if issues else 0


if __name__ == "__main__":
    sys.exit(main())
