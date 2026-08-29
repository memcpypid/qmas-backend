#!/bin/sh

set -eu

root_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
service=${1:-*}

tail -n 100 -f "$root_dir"/.dev/logs/$service.log
