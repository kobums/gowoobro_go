package rest

import (
	"errors"
	"net/http"
	"strings"

	"gowoobro/controllers"
	"gowoobro/models"
)

// LegaldocController 는 약관·개인정보 처리방침 등 법적 문서를 다룬다.
//
// 공개 조회(Current, Read)는 시행된 버전과 시행 예정인 버전을 내준다. 시행 예정인
// 버전은 바뀔 날짜와 내용을 시행일 전에 알리려고 공개한다 — 개인정보 처리방침은
// 바꾸기 전에 알려야 한다. 한 번도 현재 문서가 되지 못하는 버전(더 높은 버전이 같은
// 날이나 먼저 시행되는 버전)은 내주지 않는다. 고르는 규칙은 models.SplitLegaldocs 에 있다.
// 모든 버전 목록은 관리자 전용인 Index 로만 볼 수 있다. 어느 경로가 공개인지는
// router/auth.go 의 isPublicPath 가 정한다.
type LegaldocController struct {
	controllers.Controller
}

// legaldocVersion 은 버전 목록에 쓰는 요약이다. 본문은 뺀다.
type legaldocVersion struct {
	Id            int64  `json:"id"`
	Version       int    `json:"version"`
	Effectivedate string `json:"effectivedate"`
}

func (c *LegaldocController) fail(code int, err error) {
	c.Code = code
	c.Error(err)
}

// setVersions 는 버전 요약 목록을 name 으로 싣는다. 비어 있어도 [] 로 싣는다.
func (c *LegaldocController) setVersions(name string, items []models.Legaldoc) {
	versions := make([]legaldocVersion, 0, len(items))
	for _, v := range items {
		versions = append(versions, legaldocVersion{Id: v.Id, Version: v.Version, Effectivedate: v.Effectivedate})
	}
	c.Set(name, versions)
}

// Index 는 한 프로젝트의 모든 버전을 돌려준다(관리자 전용, 시행 전 포함).
func (c *LegaldocController) Index(project int64) {
	if project <= 0 {
		c.fail(http.StatusBadRequest, errors.New("project is required"))
		return
	}

	manager := models.NewLegaldocManager(c.NewConnection())
	c.Set("items", manager.FindByProject(project))
	c.Set("today", models.LegaldocToday())
}

// Current 는 지금 시행 중인 문서(item), 그동안 시행된 버전 목록(versions, 최신순),
// 시행 예정인 버전 목록(upcoming, 시행일이 이른 것부터), 서버 기준 오늘(today)을 돌려준다.
// 언어는 models.PickLegaldocLang 이 고른다 — 요청한 언어에 시행된 문서가 없으면 한국어 문서다.
// 시행된 버전이 없으면(처음 낸 버전이 아직 시행 전) item 은 null 이고 upcoming 만 채워진다.
func (c *LegaldocController) Current(project int64, doctype string, lang string) {
	manager := models.NewLegaldocManager(c.NewConnection())
	today := models.LegaldocToday()

	// 저장할 때처럼(Legaldoc.Normalize) 맞춘다. 언어는 Go 에서 비교하므로 대소문자가 달라도 같은 언어로 봐야 한다.
	doctype = strings.ToLower(strings.TrimSpace(doctype))
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "" {
		lang = "ko"
	}

	docs := manager.FindByType(project, doctype)
	effective, upcoming := models.SplitLegaldocs(docs, models.PickLegaldocLang(docs, lang, today), today)

	c.Set("today", today)
	c.setVersions("versions", effective)
	c.setVersions("upcoming", upcoming)

	if len(effective) == 0 {
		c.Set("item", nil)
		return
	}
	c.Set("item", effective[0])
}

// Read 는 특정 버전과 같은 문서(프로젝트·종류·언어)의 versions·upcoming·today 를 돌려준다.
// 시행된 버전과 시행 예정인 버전만 내준다(models.IsPublicLegaldoc). 한 번도 현재 문서가 되지
// 못하는 버전은 없는 버전과 똑같이 item 만 null 로 돌려준다 — 둘을 구별할 수 없게 한다.
func (c *LegaldocController) Read(id int64) {
	manager := models.NewLegaldocManager(c.NewConnection())
	today := models.LegaldocToday()

	item := manager.Get(id)
	if item == nil {
		c.Set("item", nil)
		return
	}

	docs := manager.FindByType(item.Project, item.Type)
	if !models.IsPublicLegaldoc(docs, *item, today) {
		c.Set("item", nil)
		return
	}

	effective, upcoming := models.SplitLegaldocs(docs, item.Lang, today)
	c.Set("item", item)
	c.Set("today", today)
	c.setVersions("versions", effective)
	c.setVersions("upcoming", upcoming)
}

// Insert 는 새 버전을 등록한다. 버전 번호는 서버가 매긴다.
func (c *LegaldocController) Insert(item *models.Legaldoc) {
	item.Normalize()
	if err := item.Validate(); err != nil {
		c.fail(http.StatusBadRequest, err)
		return
	}

	conn := c.NewConnection()

	if models.NewProjectsManager(conn).Get(item.Project) == nil {
		c.fail(http.StatusBadRequest, errors.New("project not found"))
		return
	}

	manager := models.NewLegaldocManager(conn)
	if err := manager.Insert(item); err != nil {
		c.fail(http.StatusInternalServerError, errors.New("insert failed"))
		return
	}

	c.Set("id", item.Id)
	c.Set("version", item.Version)
}

// pending 은 id 의 문서가 아직 시행 전이라 고칠 수 있는지 확인한다.
func (c *LegaldocController) pending(manager *models.LegaldocManager, id int64, today string) *models.Legaldoc {
	saved := manager.Get(id)
	if saved == nil {
		c.fail(http.StatusNotFound, errors.New("not found"))
		return nil
	}
	if saved.Effectivedate <= today {
		// 이미 시행된 문서는 사용자가 동의한 내용이다. 고치지 않고 새 버전을 쌓는다.
		c.fail(http.StatusConflict, errors.New("already effective; register a new version instead"))
		return nil
	}
	return saved
}

// Update 는 시행 전인 버전의 제목·본문·시행일을 고친다.
func (c *LegaldocController) Update(item *models.Legaldoc) {
	manager := models.NewLegaldocManager(c.NewConnection())
	today := models.LegaldocToday()

	saved := c.pending(manager, item.Id, today)
	if saved == nil {
		return
	}

	// 어느 프로젝트의 어떤 문서인지는 바꿀 수 없다. 버전 번호가 거기에 묶여 있다.
	item.Project, item.Type, item.Lang = saved.Project, saved.Type, saved.Lang
	item.Normalize()
	if err := item.Validate(); err != nil {
		c.fail(http.StatusBadRequest, err)
		return
	}

	if _, err := manager.UpdatePending(item, today); err != nil {
		c.fail(http.StatusInternalServerError, errors.New("update failed"))
	}
}

// Delete 는 시행 전인 버전을 지운다.
func (c *LegaldocController) Delete(id int64) {
	manager := models.NewLegaldocManager(c.NewConnection())
	today := models.LegaldocToday()

	if c.pending(manager, id, today) == nil {
		return
	}

	if _, err := manager.DeletePending(id, today); err != nil {
		c.fail(http.StatusInternalServerError, errors.New("delete failed"))
	}
}
