#!/bin/bash
# run-e2e-tests.sh
# Script to run the real end-to-end tests
# Usage:
#   1. Open https://sploitus.com in your browser
#   2. F12 > Application > Cookies > copy the whole cookie string
#   3. Run: SPLOITUS_COOKIE="cookie_string" ./run-e2e-tests.sh
#   4. (Optional) set a proxy: SPLOITUS_PROXY="http://localhost:8080" ./run-e2e-tests.sh

set -e

if [ -z "$SPLOITUS_COOKIE" ]; then
    echo "❌ Please set the SPLOITUS_COOKIE environment variable first"
    echo ""
    echo "Usage:"
    echo "  1. Open https://sploitus.com in Chrome"
    echo "  2. Press F12 to open the developer tools"
    echo "  3. Go to Application > Cookies > sploitus.com"
    echo "  4. Right-click any cookie > copy all cookies"
    echo "  5. Run:"
    echo "     SPLOITUS_COOKIE='_ym_uid=...; cf_clearance=...' ./run-e2e-tests.sh"
    exit 1
fi

echo "🚀 Running real end-to-end tests..."
echo "Cookie length: ${#SPLOITUS_COOKIE} characters"
echo ""

export SPLOITUS_COOKIE

go test ./pkg/sploitus -run "TestE2E" -v -count=1 2>&1 | grep -E "PASS|FAIL|SKIP|---"