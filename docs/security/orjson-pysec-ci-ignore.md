# CI: временное игнорирование PYSEC по orjson

**Статус:** активно, пока в PyPI нет исправленной версии orjson (OSV: уязвимости через 3.13.0 включительно, fixed — нет).

В blocking-шаге `backend-security-audit` и в `scripts/security-audit-backend.sh` для `uv audit` задано `--ignore-until-fixed` для:

| ID | Суть (кратко) |
|---|---|
| PYSEC-2026-4405 | UAF / memory safety в Rust-части |
| PYSEC-2026-4403 | hash-collision / DoS |
| PYSEC-2026-4406 | integer overflow |

Обновление пина orjson без смены fixed-версии в OSV CI не разблокирует — флаги снимать после появления patched release и обновления lockfile.