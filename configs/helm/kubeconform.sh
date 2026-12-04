#!/usr/bin/env bash
# Render a chart with each CI values file and validate the output with kubeconform.
# Usage: hack/kubeconform.sh <chart-dir>
# Environment: KUBERNETES_VERSION (default 1.34.0), CRD_SCHEMAS (default <chart>/crds-schemas).
set -Eeuo pipefail

main() {
  local chart="${1:?usage: kubeconform.sh <chart-dir>}"
  local k8s_version="${KUBERNETES_VERSION:-1.34.0}"
  local crd_schemas="${CRD_SCHEMAS:-${chart}/crds-schemas}"
  local values_files=("${chart}"/ci/*-values.yaml)

  if [[ ! -e "${values_files[0]}" ]]; then
    values_files=("${chart}/values.yaml")
  fi

  local values
  for values in "${values_files[@]}"; do
    echo "kubeconform: ${chart} with ${values}" >&2
    helm template agent-proof-check "${chart}" --values "${values}" \
      | kubeconform -strict -summary \
        -kubernetes-version "${k8s_version}" \
        -schema-location default \
        -schema-location "${crd_schemas}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json"
  done
}

main "$@"
