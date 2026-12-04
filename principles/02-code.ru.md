# Код

Код, написанный агентом, не проходит ревью по предсказуемым причинам: комментарии повторяют следующую строку, проверяются состояния, которые типы уже исключают, клиент завёрнут в обёртку, переименовывающую его методы, рядом с готовым помощником в соседнем пакете появляется второй такой же, а на месте реализации остаётся заглушка с TODO. В диффе каждая такая мелочь выглядит безобидно, а вместе они дают код, который никто не хочет сопровождать. Большую часть этого ловят линтеры, поэтому правила ниже опираются на линтеры, а остальное оставляют ревью.

Конфиги линтеров лежат в `configs/<язык>`; репозитории, у которых уже есть собственный конфиг, сохраняют его.

### C-01 Имя говорит, чем вещь является в предметной области

Длина имени соответствует области видимости: `i` в цикле из трёх строк, `renderTenantNamespace` для экспортируемой функции. Пакеты, файлы и типы не называются `utils`, `helpers`, `common`, `misc`, `manager`, `data` или `info`.

Плохо: `func processData(d *Data) (*Result, error)` в `pkg/utils/helpers.go`. Хорошо: `func renderTenantNamespace(t *v1alpha1.Tenant) (*corev1.Namespace, error)` в `internal/tenant/namespace.go`.

Чем обеспечивается: revive `var-naming` (`configs/go`); ревью.

### C-02 Ограничивать сложность, а не длину

Функция занимает столько места, сколько нужно одной мысли. Её делят, когда у части есть собственное имя и её можно прочитать отдельно, а не нарезают на цепочки функций по три строки, понятные только вместе.

Чем обеспечивается: `gocognit` 20 и `nestif` 4 (`configs/go`); ESLint `complexity` 15 или Biome `noExcessiveCognitiveComplexity` (`configs/typescript`); ruff `C901` 10 (`configs/python`).

### C-03 Комментарий объясняет зачем

У экспортируемого API есть документирующий комментарий с контрактом, единицами измерения и случаями ошибок. Остальные комментарии фиксируют причину, ограничение или неожиданность. Комментарии, пересказывающие код, заголовки-баннеры и журналы изменений в комментариях удаляются.

Плохо: `// Increment retry counter` над `retries++`. Хорошо: `// Requeue instead of returning the error: concurrent tenant updates return 409 and backoff would delay status by minutes.`

Чем обеспечивается: revive `exported` и `package-comments` (`configs/go`); ревью.

### C-04 Ошибку обрабатывают один раз

Ошибку либо обрабатывают, либо возвращают с контекстом. Её никогда не записывают в лог, чтобы тут же вернуть, и никогда не выбрасывают.

Плохо: `if err != nil { log.Error(err, "failed"); return err }`, `_ = r.Status().Update(ctx, obj)`, `catch (e) { console.log(e) }`. Хорошо: `return fmt.Errorf("update status of %s: %w", klog.KObj(obj), err)`.

Чем обеспечивается: `errcheck`, `errorlint`, `nilerr`, `nilnesserr`, `wrapcheck` (`configs/go`); `no-floating-promises` и `no-empty` (`configs/typescript`); ruff `BLE001`, `S110`, `E722` (`configs/python`).

### C-05 Сообщение говорит, что случилось, с чем и что делать дальше

Строки ошибок в Go пишутся со строчной буквы, начинаются с контекста, не заканчиваются знаком препинания и не начинаются с «failed to». Сообщения лога состоят из постоянного текста и пар ключ — значение.

Плохо: `invalid input`. Хорошо: `tenant "acme": spec.quota.cpu "4x" is not a quantity (example: "4" or "500m")`.

Чем обеспечивается: staticcheck `ST1005`, revive `error-strings`, `loggercheck`, `sloglint` (`configs/go`).

### C-06 Проверять на границе, доверять внутри

Данные от пользователей, из сети, из файлов, из спецификаций пользовательских ресурсов и из переменных окружения проверяются один раз там, где входят в систему: схемой CRD, `values.schema.json`, парсером zod или valibot сразу после запроса, `Args` в cobra. Код за границей не перепроверяет то, что уже гарантирует компилятор.

Чем обеспечивается: `@typescript-eslint/no-unnecessary-condition` (`configs/typescript`); проверки staticcheck на мёртвые условия; ревью.

### C-07 Строить только то, у чего сегодня есть вызывающий

Никаких опций, флагов, ключей конфига, интерфейсов, обобщённых параметров и точек расширения без вызывающего кода. Прежде чем писать помощник, нужно поискать готовый в репозитории. Дублирование знания устраняют сразу, а повторяющийся текст терпят до третьей копии.

Чем обеспечивается: `unparam`, `unused`, `dupl` (`configs/go`); `knip`, `jscpd` (`configs/typescript`); ревью.

### AP-STUB-001 В законченной работе нет заглушек

Никаких `TODO: implement`, `panic("not implemented")`, `throw new Error("not implemented")`, `return nil // stub`, захардкоженных образцов данных вместо логики и пустых экспортируемых функций. Оставшийся `TODO` ссылается на задачу: `// TODO(#123): ...`. Если что-то не реализовано, работа не закончена (см. A-03).

Чем обеспечивается: `agent-proof stubs` (CI и хук остановки); `godox`, `forbidigo` (`configs/go`).

### AP-SUPP-001 Подавление предупреждения называет правило и причину

Плохо: `//nolint`, `// eslint-disable-next-line`, `# noqa`. Хорошо: `//nolint:gosec // G204: the binary path is fixed and arguments come from a typed enum`.

Чем обеспечивается: `agent-proof tamper`; `nolintlint` с `require-specific` и `require-explanation` (`configs/go`); `reportUnusedDisableDirectives` (`configs/typescript`); ruff `RUF100`, `PGH004`.

### AP-PROD-001 Рабочий код никогда не знает, что его тестируют

Код вне тестов не вызывает `testing.Testing()`, не читает флаги `test.*`, не смотрит на `os.Args[0]` и не ветвится по `CI`, `VITEST` или `NODE_ENV === 'test'`. Код, который под тестом ведёт себя иначе, проходит тест и ломается в работе.

Чем обеспечивается: `agent-proof tamper` в CI.

### AP-SIZE-001 Одна цель на пулл-реквест

Пулл-реквест меняет не больше 400 строк, не считая сгенерированных, и делает одно дело. Рефакторинг и изменение поведения идут отдельными коммитами, а наведение порядка ограничено тем кодом, который всё равно правится. Сгенерированные файлы, вендоренные чарты и lock-файлы исключаются в `.agent-proof.yaml`.

Чем обеспечивается: `agent-proof size` в CI; порог `limits.prChangedLines`.

### C-08 Go: контекст передаётся внутрь, выход только из main

`ctx context.Context` идёт первым параметром и передаётся от точки входа; его не сохраняют в структуре и не заменяют на `context.Background()` ниже `main`. `cmd/<binary>/main.go` разбирает флаги и вызывает `run(ctx) error`, а `os.Exit` и `panic` больше нигде не встречаются. Контроллеры пишут лог через `log.FromContext(ctx)`, CLI — через `log/slog`; `fmt.Println` логгером не считается. Из стандартной библиотеки берутся `slices`, `maps`, `min`, `max` и `errors.Join`.

Чем обеспечивается: `contextcheck`, `containedctx`, `noctx`, `forbidigo`, revive `deep-exit`, `modernize` (`configs/go`).

### C-09 TypeScript: первый линтер — компилятор

`tsc --noEmit` запускается в CI со `strict`, `noUncheckedIndexedAccess` и `exactOptionalPropertyTypes`. Никаких `any`, непроверенных приведений разобранных данных и `!` без комментария. Каждый промис ожидается через `await`, возвращается или явно отбрасывается через `void` с обработчиком ошибки. Состояние описывается исчерпывающим объединением типов, а не набором булевых флагов. Экспорт только именованный, без файлов-реэкспортёров.

Плохо: `const user = (await res.json()) as User`. Хорошо: `const user = UserSchema.parse(await res.json())`.

Чем обеспечивается: `tsc --noEmit`; typescript-eslint `strictTypeChecked` или Biome (`configs/typescript`).

### C-10 Bash служит связкой и занимает меньше ста строк

Скрипт начинается с `#!/usr/bin/env bash`, однострочного описания назначения и `set -Eeuo pipefail` и проходит `shellcheck` без замечаний. Ожидаемый ненулевой код возврата обрабатывается явно (`if ! grep -q ...`, `--ignore-not-found`), а голый `|| true` требует комментария. Скрипт, который разбирает JSON или YAML сложнее однострочника на `jq`, переписывают на Go или Python.

Чем обеспечивается: `shellcheck` и `shfmt` (`configs/shell`); `actionlint` для встроенных блоков `run:`.

### C-11 Скрипты на Python — типизированные скрипты uv

Скрипт объявляет зависимости прямо в файле (`# /// script`), снабжён аннотациями типов и функцией `main() -> int` и проходит `ruff check` и `ruff format --check`. Конструкция `except Exception: pass` недопустима ни в каком случае.

Чем обеспечивается: ruff (`configs/python`).

### C-12 Чарты Helm строгие и детерминированные

У каждого чарта есть `values.schema.json` с `additionalProperties: false`, а у каждого значения — комментарий. Два рендера дают одинаковый результат: никаких случайных и зависящих от времени функций. Образы задаются репозиторием, тегом и дайджестом, никогда `latest`; селекторы используют только неизменяемые метки; в шаблонах не больше двух уровней вложенности `if` и `range`.

Плохо: `checksum/config: {{ randAlphaNum 8 }}`, из-за чего Flux обновляет релиз при каждом согласовании. Хорошо: контрольная сумма отрендеренного ConfigMap.

Чем обеспечивается: `helm lint --strict`, `kubeconform -strict`, сравнение двух рендеров (`configs/helm`; workflow `helm-chart` в v0.2).

## Что почитать

- [research/02-clean-code.md, раздел Synthesis](../../research/02-clean-code.md#synthesis): полный набор правил по языкам, рекомендуемый конфиг golangci-lint и таблица обнаружения типичного нейросетевого мусора.
- [research/00-own-practices.md, F3 и F4](../../research/00-own-practices.md#f3-simplified-substitute-instead-of-the-designed-mechanism-disabling-instead-of-replacing).
