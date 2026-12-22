# Порог для правил из ответов: план реализации

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** правило из ответа в треде сохраняется только для договорённости команды или факта, которого не видно из репозитория.

**Architecture:** модель вместе с правилом возвращает основание и дословную фразу из ответа, решение о сохранении принимает код (`threshold.go`). Один и тот же отбор стоит на извлечении из ответа и на поле `learning` в ответе чата.

**Tech Stack:** Go, стандартный `testing`, стенд `internal/review/reviewtest`, CLI `claude` для прогона на настоящей модели.

**Spec:** `docs/superpowers/specs/2026-12-22-learning-threshold-design.md`

## Global Constraints

- Сохраняются только основания `convention` и `external_fact`; `repo_fact`, `this_case`, пустое и неизвестное — нет. При сомнении не сохраняем.
- Фраза ищется в новом ответе без учёта регистра и пробелов.
- Не меняются: `запомни` / `забудь`, «не страшно», синтез правил из закрытых без правок замечаний, сохранённые правила.
- Репозиторий публичный: никаких названий, имён и цитат из рабочего GitLab в коде, тестах и документах.
- Боевой код покрывается тестами на 100% (`CLAUDE.md`).

## Review Focus

- Фраза совпадает по словам, но с переносами строк или в кавычках → принимается (задача 1).
- Модель процитировала замечание бота или прошлый ответ, а не новый → отказ (задача 1).
- «Не запоминай, но почему …?» → ответ есть, правила нет, даже если чат прислал `learning` (задача 2).
- «Не страшно, не запоминай» под блокирующим замечанием → блокировка всё равно снимается (задача 2).
- `learning` из чата без `basis`/`quote` → ответ публикуется без правила и без ошибки (задача 2).

---

### Task 1: Отбор по основанию и фразе в извлечении

**Files:**
- Create: `internal/review/learning/threshold.go`, `internal/review/learning/threshold_test.go` (package `learning`)
- Modify: `internal/review/learning/learn.go` (схема, `ExtractOutput`, инструкция, `HandleThreadReply`), `internal/review/reviewtest/learn.go` (`LearnJSON`), `internal/review/learning/learn_reviewer_test.go`

**Interfaces:**
- Produces: константы `BasisConvention = "convention"`, `BasisExternalFact = "external_fact"`, `BasisRepoFact = "repo_fact"`, `BasisThisCase = "this_case"`; `func ruleRefusal(basis, quote, reply string) string` (пустая строка — можно сохранять, иначе причина для лога); поля `ExtractOutput.Basis string` (`json:"basis"`), `ExtractOutput.Quote string` (`json:"quote"`).

- [ ] **Step 1: Тест**

```go
func TestRuleRefusal(t *testing.T) {
	const reply = "Это не баг:\nретраи   делает API-шлюз."
	for _, c := range []struct {
		name, basis, quote string
		ok                 bool
	}{
		{"external fact", BasisExternalFact, "ретраи делает API-шлюз", true},
		{"convention", BasisConvention, "Ретраи делает api-шлюз", true},
		{"line break and guillemets", BasisExternalFact, "«это не баг: ретраи делает API-шлюз»", true},
		{"repo fact", BasisRepoFact, "ретраи делает API-шлюз", false},
		{"this case", BasisThisCase, "ретраи делает API-шлюз", false},
		{"no basis", "", "ретраи делает API-шлюз", false},
		{"unknown basis", "other", "ретраи делает API-шлюз", false},
		{"quote from elsewhere", BasisConvention, "нет ретраев при вызове", false},
		{"empty quote", BasisConvention, "  ", false},
		{"one word", BasisConvention, "ретраи", false},
	} {
		if got := ruleRefusal(c.basis, c.quote, reply); (got == "") != c.ok {
			t.Errorf("%s: refusal %q", c.name, got)
		}
	}
}
```

В `learn_reviewer_test.go` добавить `TestThreadReplyRefusedRuleIsNotSaved`: `DisagreementThread`, ответ модели `Learn: true, Basis: BasisRepoFact` с верной фразой → правил 0, `h.GL.Replies` пуст.

- [ ] **Step 2:** `go test ./internal/review/learning/ -run 'RuleRefusal|RefusedRule'` — FAIL (`undefined: ruleRefusal`).

- [ ] **Step 3: Реализация**

`ruleRefusal` сравнивает `learn.NormalizeKey(quote)` с `learn.NormalizeKey(reply)`; в фразе не меньше двух слов. В `ExtractSchema` `basis` (enum из четырёх констант) и `quote` обязательны. В `HandleThreadReply` отказ приравнивается к `learn: false` (до проверки `duplicate_of`), причина пишется в лог; ответом считается `marker.StripNoteMarkers(note.Body)`.

В `extractSystemTmpl` пункт «Learn ONLY when …» заменить на:

```
- Learn ONLY when the new reply states a team convention meant for future reviews (basis "convention"), or a fact that CANNOT be seen in the repository: a gateway, infrastructure, another service, a deployment or team process (basis "external_fact").
- An explanation that can be checked in the repository's code, tests or documentation is basis "repo_fact": do not learn it, the reviewer can read it. A decision about this place or this merge request, or a temporary limitation ("for now", "in this version", "until X is done"), is basis "this_case": do not learn it.
- A detailed, convincing explanation why the code is correct is NOT by itself a rule. When unsure, do not learn.
- "quote": copy verbatim from the new reply the phrase that states the convention or the external fact; empty when learn is false.
```

`LearnJSON` сохраняет сигнатуру и ставит `Basis: learning.BasisExternalFact`, `Quote: "ретраи делает API-шлюз"`. Тестам с другим текстом ответа и литералам `Learn: true` задать `Basis` и `Quote` из их ответа.

- [ ] **Step 4:** `go test ./internal/review/...` — PASS.
- [ ] **Step 5:** commit `feat(learn): save a reply rule only for a convention or an external fact`.

---

### Task 2: Тот же порог в чате и просьба не запоминать

**Files:**
- Modify: `internal/review/learning/chat.go`, `internal/review/learning/learn.go`, `internal/review/learning/learn_reviewer_test.go`, `docs/features/learning.md`

**Interfaces:**
- Consumes: `ruleRefusal`, константы `Basis*`.
- Produces: `ExtractOutput.OptOut bool` (`json:"opt_out"`, обязательное в схеме); неэкспортируемые `withoutLearning(ctx context.Context) context.Context` и `learningBarred(ctx context.Context) bool`; поля `basis`, `quote` в `chatLearning` и в схеме `learning` (обязательные).

- [ ] **Step 1: Тесты**

- `TestThreadReplyOptOut`: ответ «так и задумано, не запоминай это», модель вернула `OptOut: true, Learn: true, Basis: BasisConvention, Quote: "так и задумано"` → один запуск, правил 0, ответов 0.
- `TestThreadReplyOptOutWithQuestion`: «не запоминай это, но почему не блокирует?», `OptOut: true, Question: true`; чат возвращает `learning` с `basis: convention` и верной фразой → два запуска, ответ опубликован без «Запомнил», правил 0.
- `TestThreadReplyOptOutStillDismisses`: блокирующий тред, «не страшно, не запоминай», `OptOut: true, Dismiss: true` → `h.GL.Resolved == ["d-find"]`, правил 0.
- `TestChatLearningRefused`: таблица: `basis: repo_fact`; `learning` без `basis` и `quote` → ответ равен тексту `reply`, правил 0.
- `TestChatGetsRulesAndLearns`: добавить в `learning` `"basis": "external_fact", "quote": "это однопоточный код"`.

- [ ] **Step 2:** `go test ./internal/review/learning/` — FAIL (`unknown field OptOut`).

- [ ] **Step 3: Реализация**

`LearnFromChat` возвращает "" при `learningBarred(ctx)` или непустом `ruleRefusal(basis, quote, job.Question)` (отказ в лог). `HandleThreadReply` при `OptOut` не сохраняет правило и передаёт в `l.Chat` контекст `withoutLearning(ctx)`.

В `extractSystemTmpl` добавить:

```
- Set "opt_out" to true when the new reply asks the bot not to remember it or not to make a rule of it; then "learn" is false. Such a request is not a question: "question" stays false unless the reply also asks something else.
```

В `ChatLearnNote` заменить условие на тот же смысл: `learning` только для договорённости или внешнего факта, с `basis` и `quote`; не заполнять для проверяемого по репозиторию, временного, разового и когда просят не запоминать. Подстроки `Only when this thread was started by you` и `fill "learning"` сохранить (на них стоят тесты).

В `docs/features/learning.md` разделы «Обучение на ответах» и «В вопросе боту»: что запоминается, что нет, и что делает «не запоминай».

- [ ] **Step 4:** `go test ./... && scripts/coverage.sh` — PASS, пороги не нарушены.
- [ ] **Step 5:** commit `feat(learn): apply the threshold in chat and honour "do not remember"`.

---

### Task 3: Прогон на настоящей модели

**Files:**
- Create: `internal/review/learning/threshold_eval_test.go` (package `learning`), `internal/review/learning/testdata/learn_eval.json`
- Вне репозитория: `~/.local/share/reviewbot-eval/cases.json`

**Interfaces:**
- Consumes: `extractSystemTmpl`, `extractUserTmpl`, `ExtractSchema`, `ruleRefusal`.
- Формат случая: `{"name", "title", "remark", "reply", "want_rule": bool, "want_opt_out": bool}`.

- [ ] **Step 1:** `TestLearnEval` пропускается без `LEARN_EVAL=1`. Берёт `testdata/learn_eval.json` и, если задан, файл из `LEARN_EVAL_CASES`. На каждый случай запускает `claude` с моделью `haiku` в `t.TempDir()`, без инструментов, с флагами как в `internal/claude/args.go`. «Правило есть» = `Learn && !OptOut && ruleRefusal(...) == ""`. Печатает по строке на случай и два счёта: лишние правила и потерянные.

- [ ] **Step 2:** выдуманные случаи в `testdata`:

| reply | want_rule | want_opt_out |
|---|---|---|
| это не баг, ретраи делает API-шлюз | true | false |
| у нас так принято: godoc в internal/ не пишем | true | false |
| секреты в прод подставляет оператор при выкладке, в репозитории их нет | true | false |
| проверил: пустой хэш отклоняется в parser.go до записи, тест это покрывает | false | false |
| порядок отката описан в docs/deploy.md, оставляем как есть | false | false |
| в этой версии так, восстановление добавим вместе с исполнителем | false | false |
| не страшно | false | false |
| решение временное. не сохраняй это в память | false | true |

- [ ] **Step 3:** в локальный файл перенести реальные ответы без исправлений из тредов, по которым бот создал правила (брать через `glab`, только чтение), все с `want_rule: false`.

- [ ] **Step 4:** `LEARN_EVAL=1 LEARN_EVAL_CASES=$HOME/.local/share/reviewbot-eval/cases.json go test ./internal/review/learning/ -run LearnEval -v`. Цель: выдуманные случаи с `want_rule: true` сохраняются все; на остальных лишних правил не больше 2. Если хуже — править инструкцию и повторить, не больше трёх раз; итоговые числа сообщить как есть.

- [ ] **Step 5:** `go test ./...` — PASS; commit `test(learn): real-model evaluation of the learning threshold`.
