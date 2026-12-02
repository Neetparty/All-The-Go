#!/bin/sh
set -eu

cd "$(git rev-parse --show-toplevel)"

current_path=$(git config --get core.hooksPath || :)
if [ -n "$current_path" ] && [ "$current_path" != '.githooks' ]; then
	printf 'มี core.hooksPath ตั้งไว้อยู่แล้ว: %s\n' "$current_path" >&2
	exit 1
fi

# ตรวจ hook เดิมก่อนเปลี่ยนจาก default hooks directory
if [ -z "$current_path" ]; then
	hook_dir=$(git rev-parse --git-path hooks)
	for hook in "$hook_dir"/*; do
		[ -x "$hook" ] && [ -f "$hook" ] || continue
		case "$hook" in
			*.sample) continue ;;
		esac
		printf 'พบ hook เดิม: %s\nโปรดตรวจสอบก่อนเปลี่ยน hooks path\n' "$hook" >&2
		exit 1
	done
fi

for hook in pre-commit pre-push; do
	if [ ! -x ".githooks/$hook" ]; then
		printf 'ไม่พบ hook ที่รันได้: .githooks/%s\n' "$hook" >&2
		exit 1
	fi
done

git config --local core.hooksPath .githooks
printf 'ติดตั้ง Git hooks สำหรับ repository นี้แล้ว\n'
