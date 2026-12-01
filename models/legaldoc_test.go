package models

import (
	"encoding/json"
	"fmt"
	"testing"
)

const testToday = "2026-12-01"

func testDoc(id int64, lang string, version int, effectivedate string) Legaldoc {
	return Legaldoc{Id: id, Project: 1, Type: "privacy", Lang: lang, Version: version, Title: "개인정보 처리방침", Body: "본문", Effectivedate: effectivedate}
}

func docIDs(docs []Legaldoc) string {
	ids := make([]int64, 0, len(docs))
	for _, d := range docs {
		ids = append(ids, d.Id)
	}
	return fmt.Sprint(ids)
}

func TestSplitLegaldocs(t *testing.T) {
	tests := []struct {
		name      string
		docs      []Legaldoc
		effective string // 기대하는 id 순서
		upcoming  string
	}{
		{"시행된 버전만 있으면 높은 버전부터",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-11-20")}, "[2 1]", "[]"},
		{"오늘 시행되는 버전은 시행된 버전이다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, testToday)}, "[2 1]", "[]"},
		{"내일 시행되는 버전은 시행 예정이다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-12-02")}, "[1]", "[2]"},
		{"시행 예정 버전이 여럿이면 시행일이 이른 것부터",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(3, "ko", 3, "2026-12-20"), testDoc(2, "ko", 2, "2026-12-08")}, "[1]", "[2 3]"},
		{"지금 문서보다 낮은 시행 전 버전은 지금 문서가 못 되므로 뺀다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-12-20"), testDoc(3, "ko", 3, "2026-11-25")}, "[3 1]", "[]"},
		{"더 높은 버전이 먼저 시행되면 낮은 시행 전 버전은 뺀다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-12-20"), testDoc(3, "ko", 3, "2026-12-10")}, "[1]", "[3]"},
		{"사이에 낀 시행 전 버전만 밀려난다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-12-08"), testDoc(3, "ko", 3, "2026-12-20"), testDoc(4, "ko", 4, "2026-12-15")}, "[1]", "[2 4]"},
		{"같은 날 시행될 두 버전은 높은 버전만 알린다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-12-08"), testDoc(3, "ko", 3, "2026-12-08")}, "[1]", "[3]"},
		// 운영 데이터에 있는 경우다: 1판을 올리고 몇 시간 뒤 같은 시행일로 고친 2판을 올렸다.
		// 1판도 그사이 현재 문서였을 수 있으므로 이전 버전에 남긴다.
		{"같은 날 시행된 두 버전은 둘 다 이전 버전에 남긴다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-11-10")}, "[2 1]", "[]"},
		// 시행일이 지나도 현재 문서였던 적이 없으므로 '이전 버전'에도 넣지 않는다.
		{"현재 문서였던 적이 없는 시행된 버전은 이전 버전에서도 뺀다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-11-30"), testDoc(3, "ko", 3, "2026-11-25")}, "[3 1]", "[]"},
		{"시행된 버전이 없으면 시행 예정 버전만",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-12-08")}, "[]", "[1]"},
		{"다른 언어의 버전은 섞지 않는다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "en", 1, "2026-12-08"), testDoc(3, "en", 2, "2026-12-09")}, "[1]", "[]"},
		{"문서가 없으면 둘 다 빈 목록",
			nil, "[]", "[]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			effective, upcoming := SplitLegaldocs(tt.docs, "ko", testToday)
			if got := docIDs(effective); got != tt.effective {
				t.Errorf("effective = %s, want %s", got, tt.effective)
			}
			if got := docIDs(upcoming); got != tt.upcoming {
				t.Errorf("upcoming = %s, want %s", got, tt.upcoming)
			}
		})
	}
}

// 영어 문서도 같은 규칙으로 나눈다(한국어 버전은 섞지 않는다).
func TestSplitLegaldocsOtherLanguage(t *testing.T) {
	docs := []Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "en", 1, "2026-11-12"), testDoc(3, "en", 2, "2026-12-08"), testDoc(4, "ko", 2, "2026-12-09")}
	effective, upcoming := SplitLegaldocs(docs, "en", testToday)
	if got := docIDs(effective); got != "[2]" {
		t.Errorf("effective = %s, want [2]", got)
	}
	if got := docIDs(upcoming); got != "[3]" {
		t.Errorf("upcoming = %s, want [3]", got)
	}
}

// Read 가 무엇을 공개하는지는 이 함수가 정한다. 공개하면 안 되는 버전이 새어 나가지 않는지 본다.
func TestIsPublicLegaldoc(t *testing.T) {
	docs := []Legaldoc{
		testDoc(1, "ko", 1, "2026-11-10"),  // 이전 버전
		testDoc(2, "ko", 2, "2026-11-30"),  // 시행됐지만 3이 먼저 시행돼 현재 문서였던 적이 없다
		testDoc(3, "ko", 3, "2026-11-25"),  // 현재 버전
		testDoc(4, "ko", 4, "2026-12-20"),  // 5가 먼저 시행돼 현재 문서가 못 된다
		testDoc(5, "ko", 5, "2026-12-10"),  // 시행 예정
		testDoc(6, "en", 1, "2026-12-08"),  // 영어 첫 버전, 시행 예정
		testDoc(7, "ja", 1, "2026-11-10"),  // 8과 같은 날 시행됐다 — 이전 버전에 남는다
		testDoc(8, "ja", 2, "2026-11-10"),  // 현재 버전
		testDoc(9, "zh", 1, "2026-12-08"),  // 10과 같은 날 시행될 예정이라 현재 문서가 못 된다
		testDoc(10, "zh", 2, "2026-12-08"), // 시행 예정
	}
	want := map[int64]bool{1: true, 2: false, 3: true, 4: false, 5: true, 6: true, 7: true, 8: true, 9: false, 10: true}

	for _, d := range docs {
		t.Run(fmt.Sprintf("id %d", d.Id), func(t *testing.T) {
			if got := IsPublicLegaldoc(docs, d, testToday); got != want[d.Id] {
				t.Errorf("IsPublicLegaldoc(id %d) = %v, want %v", d.Id, got, want[d.Id])
			}
		})
	}
}

// 웹은 versions·upcoming 을 배열로 다룬다. 비어 있어도 null 이 아니라 [] 로 나가야 한다.
func TestSplitLegaldocsEmptyListsEncodeAsArrays(t *testing.T) {
	effective, upcoming := SplitLegaldocs(nil, "ko", testToday)
	out, err := json.Marshal(map[string]interface{}{"effective": effective, "upcoming": upcoming})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"effective":[],"upcoming":[]}`; string(out) != want {
		t.Errorf("json = %s, want %s", out, want)
	}
}

func TestPickLegaldocLang(t *testing.T) {
	tests := []struct {
		name string
		docs []Legaldoc
		lang string
		want string
	}{
		{"요청한 언어에 시행된 버전이 있으면 그 언어",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "en", 1, "2026-11-10")}, "en", "en"},
		{"요청한 언어에 문서가 없으면 한국어",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10")}, "en", "ko"},
		{"요청한 언어에 시행 예정 버전만 있으면 시행 중인 한국어 문서가 먼저다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "en", 1, "2026-12-08")}, "en", "ko"},
		{"어디에도 시행된 버전이 없으면 요청한 언어의 시행 예정 버전",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-12-08"), testDoc(2, "en", 1, "2026-12-08")}, "en", "en"},
		{"어디에도 시행된 버전이 없고 요청한 언어에 문서가 없으면 한국어 시행 예정 버전",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-12-08")}, "en", "ko"},
		{"한국어 시행 예정 버전만 있어도 한국어",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-12-08")}, "ko", "ko"},
		{"아무 버전도 없으면 요청한 언어 그대로",
			nil, "en", "en"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PickLegaldocLang(tt.docs, tt.lang, testToday); got != tt.want {
				t.Errorf("PickLegaldocLang(%q) = %q, want %q", tt.lang, got, tt.want)
			}
		})
	}
}

func TestLegaldocValidate(t *testing.T) {
	valid := func() Legaldoc {
		return Legaldoc{Project: 1, Type: "privacy", Lang: "ko", Title: "개인정보 처리방침", Body: "본문", Effectivedate: "2026-11-10"}
	}

	tests := []struct {
		name   string
		mutate func(d *Legaldoc)
		ok     bool
	}{
		{"valid", func(d *Legaldoc) {}, true},
		{"hyphenated type", func(d *Legaldoc) { d.Type = "location-terms" }, true},
		{"normalized type and lang", func(d *Legaldoc) { d.Type, d.Lang = " Privacy ", "KO" }, true},
		{"empty lang defaults to ko", func(d *Legaldoc) { d.Lang = "" }, true},

		{"no project", func(d *Legaldoc) { d.Project = 0 }, false},
		// 종류는 URL 경로 조각이 된다. 경로를 벗어나는 문자는 받지 않는다.
		{"type with slash", func(d *Legaldoc) { d.Type = "a/b" }, false},
		{"type with dots", func(d *Legaldoc) { d.Type = ".." }, false},
		{"type with space", func(d *Legaldoc) { d.Type = "privacy policy" }, false},
		{"empty type", func(d *Legaldoc) { d.Type = "" }, false},
		{"long type", func(d *Legaldoc) { d.Type = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" }, false},
		{"bad lang", func(d *Legaldoc) { d.Lang = "kor" }, false},
		{"empty title", func(d *Legaldoc) { d.Title = "  " }, false},
		{"blank body", func(d *Legaldoc) { d.Body = " \n " }, false},
		{"bad date format", func(d *Legaldoc) { d.Effectivedate = "2026/11/10" }, false},
		{"impossible date", func(d *Legaldoc) { d.Effectivedate = "2026-02-30" }, false},
		{"date with time", func(d *Legaldoc) { d.Effectivedate = "2026-11-10 00:00:00" }, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := valid()
			tt.mutate(&d)
			d.Normalize()
			err := d.Validate()
			if (err == nil) != tt.ok {
				t.Errorf("Validate() error = %v, want ok=%v", err, tt.ok)
			}
		})
	}
}
