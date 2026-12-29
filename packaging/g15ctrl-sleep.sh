#!/usr/bin/env sh
set -eu
case "${1:-}" in
  pre)
    /usr/local/bin/g15ctrl reset || true
    ;;
  post)
    ;;
esac
