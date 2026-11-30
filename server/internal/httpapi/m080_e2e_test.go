//go:build integration

package httpapi

import (
	"fmt"
	"strings"
	"testing"

	"marshrut-api/internal/content"
)

// Сквозная проверка направления M080 («Биология»): те же правила, что у других направлений —
// вариант 30 + 20 вопросов, в 1-м предмете 1 балл, во 2-м до 2 баллов (частичные баллы),
// в разборе у каждого вопроса конспект и тема банка, а прогресс подготовки копится по официальным темам.
func TestM080VariantsLikeOtherDirections(t *testing.T) {
	svc, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	e := newEnv(t)
	uid, email, pw := e.mkUser("M080")
	e.grant(uid, "M080", "ru")
	tok := e.mustLogin(email, pw)

	bankTopics := map[string]bool{}
	for _, subj := range []string{"subj1", "subj2"} {
		b, ok := svc.ProfileBank("M080", "ru", subj)
		if !ok {
			t.Fatalf("нет банка M080/%s", subj)
		}
		for _, q := range b.Questions {
			bankTopics[q.Topic] = true
		}
	}

	// 1. Предметные тесты (до 50 вопросов из банка): идеальная и неверная сдача.
	for _, subj := range []string{"subj1", "subj2"} {
		a := e.mustAttempt(tok, map[string]any{"kind": "subject", "code": "M080", "section": subj, "contentLang": "ru"})
		b, _ := svc.ProfileBank("M080", "ru", subj)
		want := len(b.Questions)
		if want > 50 {
			want = 50
		}
		if len(a.Questions) != want {
			t.Fatalf("%s: в тесте %d вопросов, ждали %d", subj, len(a.Questions), want)
		}
		seen := map[string]bool{}
		for _, q := range a.Questions {
			key := fmt.Sprint(q["text"], q["q"])
			if seen[key] {
				t.Errorf("%s: повтор вопроса в одном варианте", subj)
			}
			seen[key] = true
		}
		ans, _ := e.answersFor(a.ID, true)
		code, m0 := e.submit(tok, a.ID, ans)
		res := resultOf(m0)
		if code != 200 || res["score"].(float64) != res["total"].(float64) || res["passed"] != true {
			t.Errorf("%s: идеальная сдача: %d %v из %v", subj, code, res["score"], res["total"])
		}

		w := e.mustAttempt(tok, map[string]any{"kind": "subject", "code": "M080", "section": subj, "contentLang": "ru"})
		wrong, _ := e.answersFor(w.ID, false)
		code, m0 = e.submit(tok, w.ID, wrong)
		res = resultOf(m0)
		if code != 200 || res["score"].(float64) != 0 {
			t.Errorf("%s: неверная сдача: %d %v, ждали 0", subj, code, res["score"])
		}
	}

	// 2. Разбор: конспект и тема у каждого вопроса, тема принадлежит банку.
	a := e.mustAttempt(tok, map[string]any{"kind": "subject", "code": "M080", "section": "subj2", "contentLang": "ru"})
	ans, _ := e.answersFor(a.ID, true)
	if c, _ := e.submit(tok, a.ID, ans); c != 200 {
		t.Fatalf("submit: %d", c)
	}
	code, m := e.json("GET", "/api/attempts/"+a.ID+"/review", nil, bearer(tok))
	if code != 200 {
		t.Fatalf("review: %d", code)
	}
	for n, r := range m["review"].([]any) {
		rv := r.(map[string]any)
		if strings.TrimSpace(rv["conspect"].(string)) == "" {
			t.Errorf("в разборе вопроса %d нет конспекта", n)
		}
		if topic, _ := rv["topic"].(string); !bankTopics[topic] {
			t.Errorf("тема %q из разбора не принадлежит банку", topic)
		}
	}

	// 3. Симуляция КТ с профильным предметом (по 10 вопросов: английский, ТГО, 1-й и 2-й профильные): идеальная сдача проходит порог.
	kt := e.mustAttempt(tok, map[string]any{"kind": "kt:profile", "code": "M080", "lang": "en", "contentLang": "ru"})
	if len(kt.Questions) != 40 {
		t.Fatalf("kt:profile: %d вопросов, ждали 40", len(kt.Questions))
	}
	ktAns, _ := e.answersFor(kt.ID, true)
	code, m1 := e.submit(tok, kt.ID, ktAns)
	res := resultOf(m1)
	if code != 200 || res["score"].(float64) != res["total"].(float64) || res["passed"] != true {
		t.Errorf("kt:profile: %d %v", code, res)
	}

	// 4. Прогресс подготовки: темы в прогрессе — только темы банка, сумма topic-totals = размеру банка.
	for i := 0; i < 5; i++ {
		for _, subj := range []string{"subj1", "subj2"} {
			at := e.mustAttempt(tok, map[string]any{"kind": "subject", "code": "M080", "section": subj, "contentLang": "ru"})
			ans, _ := e.answersFor(at.ID, true)
			if c, _ := e.submit(tok, at.ID, ans); c != 200 {
				t.Fatalf("submit %s: %d", subj, c)
			}
		}
	}
	_, me := e.json("GET", "/api/me", nil, bearer(tok))
	for _, raw := range me["topicStats"].([]any) {
		ts := raw.(map[string]any)
		if sec, _ := ts["section"].(string); ts["code"] != "M080" || (sec != "subj1" && sec != "subj2") {
			continue
		}
		if !bankTopics[ts["topic"].(string)] {
			t.Errorf("в прогрессе тема %q, которой нет в банке", ts["topic"])
		}
	}
	_, totals := e.json("GET", "/api/topic-totals", nil, bearer(tok))
	for _, subj := range []string{"subj1", "subj2"} {
		b, _ := svc.ProfileBank("M080", "ru", subj)
		sum := 0
		for _, n := range totals["M080"].(map[string]any)[subj].(map[string]any) {
			sum += int(n.(float64))
		}
		if sum != len(b.Questions) {
			t.Errorf("%s: в topic-totals %d вопросов, в банке %d", subj, sum, len(b.Questions))
		}
	}
}

func resultOf(m map[string]any) map[string]any {
	if r, ok := m["result"].(map[string]any); ok {
		return r
	}
	return map[string]any{"score": float64(-1), "total": float64(-2)}
}
