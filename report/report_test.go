package report

import (
	"github.com/danya-dotcom/launch-intervals/dataset"
	"strings"
	"testing"
	"time"
)

func TestHTML(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	subject := `<script>document.title='НЕБЕЗПЕЧНО'</script> <b>Тест</b> & "дані"`
	d := dataset.New(subject, []int{12, 24, 24, 72, 240}, nil, now)
	s, err := d.Series()
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	v := Build(d, a, "offline", now.Add(time.Hour))
	b, err := HTML(v)
	if err != nil {
		t.Fatal(err)
	}
	h := string(b)
	for _, want := range []string{"74.40", "372", "@media print", "Час отримання набору не змінюється під час офлайн-аналізу.", "&lt;script&gt;", "&lt;b&gt;Тест&lt;/b&gt;", "&amp;", "offline", "generator", "2026-12-17T12:00:00Z", "2026-12-17T13:00:00Z", "<td>Довгий</td><td>241–720</td><td>0</td>", "<td>24</td><td>2</td>", "<td>3</td><td>24</td>"} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(h, "<script>") || strings.Contains(h, "<b>Тест</b>") {
		t.Fatal("unescaped data")
	}
	for _, src := range []string{"{{", "{{.Unknown}}"} {
		if b, err := Render(src, v); err == nil || b != nil {
			t.Fatal("invalid template accepted")
		}
	}
}
func TestNoRepeats(t *testing.T) {
	d := dataset.New(strings.Repeat("А", 100), []int{1, 2, 3, 4, 5}, nil, time.Now())
	s, err := d.Series()
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	b, err := HTML(Build(d, a, "online", time.Now()))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(b), "Повторів немає.") != 2 {
		t.Fatal("missing empty states")
	}
}
