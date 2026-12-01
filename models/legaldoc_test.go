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
		{"시행된 판만 있으면 높은 판부터",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-11-20")}, "[2 1]", "[]"},
		{"오늘 시행되는 판은 시행된 판이다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, testToday)}, "[2 1]", "[]"},
		{"내일 시행되는 판은 시행 예정이다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-12-02")}, "[1]", "[2]"},
		{"시행 예정 판이 여럿이면 시행일이 이른 것부터",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(3, "ko", 3, "2026-12-20"), testDoc(2, "ko", 2, "2026-12-08")}, "[1]", "[2 3]"},
		{"지금 문서보다 낮은 판은 시행일이 와도 지금 문서가 못 되므로 뺀다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-12-20"), testDoc(3, "ko", 3, "2026-11-25")}, "[3 1]", "[]"},
		{"더 높은 판이 먼저 시행되면 낮은 판은 뺀다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-12-20"), testDoc(3, "ko", 3, "2026-12-10")}, "[1]", "[3]"},
		{"같은 날 시행되는 두 판은 높은 판만 남긴다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "ko", 2, "2026-12-08"), testDoc(3, "ko", 3, "2026-12-08")}, "[1]", "[3]"},
		{"시행된 판이 없으면 시행 예정 판만",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-12-08")}, "[]", "[1]"},
		{"다른 언어의 판은 섞지 않는다",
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
		{"요청한 언어에 시행된 판이 있으면 그 언어",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "en", 1, "2026-11-10")}, "en", "en"},
		{"요청한 언어에 문서가 없으면 한국어",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10")}, "en", "ko"},
		{"요청한 언어에 시행 예정 판만 있으면 시행 중인 한국어 문서가 먼저다",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-11-10"), testDoc(2, "en", 1, "2026-12-08")}, "en", "ko"},
		{"어디에도 시행된 판이 없으면 요청한 언어의 시행 예정 판",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-12-08"), testDoc(2, "en", 1, "2026-12-08")}, "en", "en"},
		{"어디에도 시행된 판이 없고 요청한 언어에 문서가 없으면 한국어 시행 예정 판",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-12-08")}, "en", "ko"},
		{"한국어 시행 예정 판만 있어도 한국어",
			[]Legaldoc{testDoc(1, "ko", 1, "2026-12-08")}, "ko", "ko"},
		{"아무 판도 없으면 요청한 언어 그대로",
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
