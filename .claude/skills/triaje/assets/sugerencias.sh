#!/usr/bin/env bash
# Run the `sugerencias` subcommand of the familista container.
# Usage: sugerencias.sh <preprod|prod> [mirando|descartar <id>]
set -euo pipefail

ENV="${1:?usage: sugerencias.sh <preprod|prod> [mirando|descartar <id>]}"
[[ "$ENV" == preprod || "$ENV" == prod ]] || { echo "env must be preprod or prod" >&2; exit 2; }
shift
# The arguments reach a root shell on the VPS: allow only these exact shapes.
if [[ $# -gt 0 ]]; then
  [[ $# -eq 2 && ( "$1" == mirando || "$1" == descartar ) && "$2" =~ ^[0-9]+$ ]] \
    || { echo "action must be: mirando <id> | descartar <id>" >&2; exit 2; }
fi

cd "${SUMI_PANEL:-$HOME/Proyectos/sumi-panel}/ansible"
# ad-hoc Ansible reuses ansible.cfg's user, key and become (plain ssh has no key)
ansible vps -b -m shell -a "c=\$(docker ps -q --filter label=com.docker.compose.project=familista-$ENV --filter label=com.docker.compose.service=app); test -n \"\$c\" || { echo 'familista-$ENV is not running' >&2; exit 1; }; docker exec \"\$c\" /familista sugerencias $*"
