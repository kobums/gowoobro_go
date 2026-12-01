package rest

import (
	"encoding/json"
	"testing"

	"gowoobro/models"
)

// 웹은 versions·upcoming 을 배열로 다룬다. 응답에 실을 때 비어 있어도 null 이 아니라 [] 여야 한다.
func TestSetVersionsEncodesEmptyListAsArray(t *testing.T) {
	var c LegaldocController
	c.Result = map[string]interface{}{}

	c.setVersions("versions", nil)
	c.setVersions("upcoming", []models.Legaldoc{{Id: 7, Version: 2, Effectivedate: "2026-12-08", Body: "본문"}})

	out, err := json.Marshal(c.Result)
	if err != nil {
		t.Fatal(err)
	}
	// 목록에는 본문을 싣지 않는다.
	if want := `{"upcoming":[{"id":7,"version":2,"effectivedate":"2026-12-08"}],"versions":[]}`; string(out) != want {
		t.Errorf("json = %s, want %s", out, want)
	}
}
