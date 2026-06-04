# Политика веток

## Правила

| Ветка | Назначение | Прямой `git push` |
|-------|------------|-------------------|
| `main` | Продакшен-релизы | **Запрещён** |
| `dev` | Интеграция, деплой на VPS | **Запрещён** |
| `feature/*` | Новая функциональность | Разрешён |
| `fix/*` | Исправления багов | Разрешён |

Изменения в `main` и `dev` — **только через Pull Request** из веток `feature/...` или `fix/...`.

Исключение: автоматические PR от **Dependabot** (`dependabot/*`) — разрешены workflow.

## Рабочий процесс

```bash
git checkout dev
git pull origin dev
git checkout -b feature/my-feature   # или fix/login-bug

# ... коммиты ...
git push -u origin feature/my-feature

# GitHub: Open PR → base: dev (или main для hotfix по договорённости)
```

После ревью — **Merge** в GitHub UI (merge / squash / rebase).

## Что включено в репозитории

1. **[`.github/workflows/branch-policy.yml`](../.github/workflows/branch-policy.yml)**  
   - PR в `main`/`dev` только с `feature/*`, `fix/*` (и `dependabot/*`)  
   - CI падает при прямом push в `main`/`dev`

2. **[`.github/rulesets/main-dev-pr-only.json`](../.github/rulesets/main-dev-pr-only.json)**  
   - Ruleset GitHub: без PR нельзя обновить защищённые ветки (даже локальный push отклонится сервером)

## Однократная настройка на GitHub (владелец репо)

```bash
gh auth login
./scripts/setup-branch-protection.sh
```

Или вручную: **Settings → Rules → Rulesets → New** — импорт логики из `main-dev-pr-only.json` (ветки `main`, `dev`, правило **Require a pull request**).

Рекомендуется в ruleset добавить **required check**: `Branch policy` / `pr-source-branch`.

## CI

Pipeline [`.github/workflows/ci.yml`](../.github/workflows/ci.yml) запускается на:

- push в `main`, `dev` (только merge-коммиты пройдут policy)
- pull_request в `main`, `dev`
