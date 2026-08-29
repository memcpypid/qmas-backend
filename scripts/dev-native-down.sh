#!/bin/sh

set -eu

root_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
pid_file="$root_dir/.dev/services.pid"

if [ ! -f "$pid_file" ]; then
  echo "Tidak ada development stack yang tercatat."
  exit 0
fi

while read -r pid service; do
  case "$pid" in
    ''|*[!0-9]*) continue ;;
  esac
  if kill -0 "$pid" 2>/dev/null; then
    echo "Menghentikan $service ($pid)..."
    kill "$pid"
  fi
done < "$pid_file"

rm "$pid_file"
echo "Development stack dihentikan."
