#!/usr/bin/env sh
# Author: Renatus Bernardo, Wolinet AI
set -eu

go list -m -f '{{.Dir}}/docs' go.laravel.com
