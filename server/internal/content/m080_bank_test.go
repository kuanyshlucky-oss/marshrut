package content

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Темы банка M080 («Биология») должны совпадать с темами «Прогресса подготовки» в кабинете
// (GOP_SUBJECTS.M080 в script.js) и с темами текстовых конспектов (LIBRARY_CONSPECTS.M080).
func TestM080TopicsMatchProgressListAndLibrary(t *testing.T) {
	raw, err := os.ReadFile("../../../script.js")
	if err != nil {
		t.Skip("script.js не найден — тест запущен вне репозитория")
	}
	js := string(raw)
	start := strings.Index(js, "GOP_SUBJECTS.M080 = [")
	if start < 0 {
		t.Fatal("в script.js нет GOP_SUBJECTS.M080")
	}
	block := js[start:]
	if end := strings.Index(block, "\n];"); end > 0 {
		block = block[:end]
	}
	var sections [2][]string
	cur := -1
	topicLine := regexp.MustCompile(`^'([^']+)'[,\s\]}]*`)
	for _, line := range strings.Split(block, "\n") {
		switch {
		case strings.Contains(line, "id: 'p1'"):
			cur = 0
		case strings.Contains(line, "id: 'p2'"):
			cur = 1
		}
		if cur < 0 {
			continue
		}
		if m := topicLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			sections[cur] = append(sections[cur], m[1])
		}
	}

	// темы конспектов библиотеки: { title: "...", body: ...
	lib := js[strings.Index(js, "LIBRARY_CONSPECTS.M080 = {"):]
	if end := strings.Index(lib, "\n};"); end > 0 {
		lib = lib[:end]
	}
	libTopics := map[string]bool{}
	for _, m := range regexp.MustCompile(`\{ title: "([^"]+)", body:`).FindAllStringSubmatch(lib, -1) {
		libTopics[m[1]] = true
	}

	s := load(t)
	for i, subj := range []string{"subj1", "subj2"} {
		b, ok := s.ProfileBank("M080", "ru", subj)
		if !ok {
			t.Fatalf("нет банка M080/%s", subj)
		}
		want := map[string]bool{}
		for _, topic := range sections[i] {
			want[topic] = true
		}
		if len(want) == 0 {
			t.Fatalf("%s: не удалось прочитать темы из script.js", subj)
		}
		got := map[string]int{}
		for _, q := range b.Questions {
			got[q.Topic]++
			if q.Topic == "" || strings.TrimSpace(q.Conspect) == "" {
				t.Errorf("%s: у вопроса %q нет темы или конспекта", subj, q.Q)
			}
		}
		for topic := range got {
			if !want[topic] {
				t.Errorf("%s: тема вопросов %q отсутствует в списке прогресса кабинета", subj, topic)
			}
		}
		for topic := range want {
			if got[topic] == 0 {
				t.Errorf("%s: по теме %q нет ни одного вопроса", subj, topic)
			}
			if !libTopics[topic] {
				t.Errorf("%s: у темы %q нет текстового конспекта в LIBRARY_CONSPECTS.M080", subj, topic)
			}
		}
	}
}

// Ни в одном предмете M080 не должно быть повторяющихся формулировок вопросов; в ботанике — не более трёх верных
// (по схеме КТ в «множественных» вопросах до трёх верных ответов).
func TestM080NoDuplicatesAndAtMostThreeCorrect(t *testing.T) {
	s := load(t)
	norm := func(x string) string { return strings.Join(strings.Fields(strings.ToLower(x)), " ") }
	for _, subj := range []string{"subj1", "subj2"} {
		b, ok := s.ProfileBank("M080", "ru", subj)
		if !ok {
			t.Fatalf("нет банка M080/%s", subj)
		}
		seen := map[string]bool{}
		for i, q := range b.Questions {
			k := norm(q.Q)
			if seen[k] {
				t.Errorf("%s[%d]: повтор формулировки %q", subj, i, q.Q)
			}
			seen[k] = true
			if len(q.Correct) > 3 {
				t.Errorf("%s[%d]: верных ответов %d (> 3)", subj, i, len(q.Correct))
			}
		}
	}
}
