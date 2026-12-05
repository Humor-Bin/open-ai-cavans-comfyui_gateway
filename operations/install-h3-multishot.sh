#!/usr/bin/env bash
set -euo pipefail

readonly pinned_commit="d7d197709fc93c1afb125e3db1dfd4ac0ae28c60"
readonly repository_url="https://github.com/jlucasmcrell/ComfyUI-H3-Multishot.git"
readonly comfy_root="${COMFYUI_ROOT:-/shortdrama/ComfyUI}"
readonly target_dir="${comfy_root}/custom_nodes/ComfyUI-H3-Multishot"

if [[ -e "${target_dir}" ]]; then
  if [[ ! -d "${target_dir}/.git" ]]; then
    echo "目标目录已存在但不是 Git 仓库: ${target_dir}" >&2
    exit 1
  fi

  actual_origin="$(git -C "${target_dir}" remote get-url origin)"
  if [[ "${actual_origin}" != "${repository_url}" ]]; then
    echo "目标目录来源不匹配: ${actual_origin}" >&2
    exit 1
  fi

  actual_commit="$(git -C "${target_dir}" rev-parse HEAD)"
  if [[ "${actual_commit}" != "${pinned_commit}" ]]; then
    echo "已安装 commit 与固定版本不一致: ${actual_commit}" >&2
    echo "请检查本地修改后再升级，脚本不会覆盖现有节点目录。" >&2
    exit 1
  fi

  echo "ComfyUI-H3-Multishot 已按固定 commit 安装: ${pinned_commit}"
  exit 0
fi

git clone --depth=1 "${repository_url}" "${target_dir}"
git -C "${target_dir}" checkout "${pinned_commit}"

actual_commit="$(git -C "${target_dir}" rev-parse HEAD)"
if [[ "${actual_commit}" != "${pinned_commit}" ]]; then
  echo "安装后 commit 校验失败: ${actual_commit}" >&2
  exit 1
fi

echo "ComfyUI-H3-Multishot 安装完成: ${pinned_commit}"
echo "重启 ComfyUI 后再调用含 H3MultishotMemorySampler 的工作流。"
