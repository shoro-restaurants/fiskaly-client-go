#!/usr/bin/env bash
# Regenerate the fiskaly SIGN IT client from the vendored OpenAPI spec.
set -euo pipefail

OAPI_CODEGEN_VERSION="v2.7.1"
SPEC="signit/spec/fiskaly.sign-it.2026-06-01.yaml"

echo "==> Generating signit/genapi from ${SPEC} ..."
go run "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@${OAPI_CODEGEN_VERSION}" \
    --config=signit/genapi/oapi-codegen.yaml "${SPEC}"

echo "==> Done."
