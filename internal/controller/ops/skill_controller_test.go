package ops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"txing-ai/internal/domain"
	toolops "txing-ai/internal/tool/ops"
)

func putJSON(t *testing.T, r *gin.Engine, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req := httptest.NewRequest(http.MethodPut, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decodeResponse(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode response failed: %v body=%s", err, w.Body.String())
	}
	return m
}

func TestOpsSkillsAdminAPIIntegration(t *testing.T) {
	db := openControllerIntegrationDB(t)
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin tx: %v", tx.Error)
	}
	defer tx.Rollback()
	if err := toolops.SeedBuiltinSkills(tx); err != nil {
		t.Fatalf("seed builtin skills: %v", err)
	}
	r := newTestRouter(tx, 992001)
	suffix := fmt.Sprintf("%06d", time.Now().UnixNano()%1_000_000)
	slug1 := "admin-skill-one-" + suffix
	slug2 := "admin-skill-two-" + suffix

	// 列表：内置 + 可用工具列表
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/skills/list?page=1&pageSize=100&builtin=true", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("list http=%d body=%s", w.Code, w.Body.String())
	}
	listResp := decodeResponse(t, w)
	if listResp["code"].(float64) != 0 {
		t.Fatalf("list failed: %s", w.Body.String())
	}
	data := listResp["data"].(map[string]interface{})
	if data["total"].(float64) < 1 {
		t.Fatalf("expected builtin skills: %s", w.Body.String())
	}
	toolsRaw := data["availableTools"].([]interface{})
	foundBlogTool := false
	for _, v := range toolsRaw {
		if v == "blog_list_articles" {
			foundBlogTool = true
		}
	}
	if !foundBlogTool {
		t.Fatalf("availableTools missing blog_list_articles: %v", toolsRaw)
	}
	items := data["list"].([]interface{})
	var builtinID int64
	for _, it := range items {
		row := it.(map[string]interface{})
		if row["slug"] == "blog-publish-ingest" {
			builtinID = int64(row["id"].(float64))
			if _, hasInstructions := row["instructions"]; hasInstructions {
				t.Fatal("list should omit instructions")
			}
		}
	}
	if builtinID == 0 {
		t.Fatal("builtin blog-publish-ingest not found in list")
	}

	// 获取内置详情
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/skills/%d", builtinID), nil))
	detailResp := decodeResponse(t, w)
	if detailResp["code"].(float64) != 0 {
		t.Fatalf("get builtin failed: %s", w.Body.String())
	}
	detail := detailResp["data"].(map[string]interface{})
	if detail["instructions"] == "" || detail["builtin"] != true {
		t.Fatalf("unexpected builtin detail: %s", w.Body.String())
	}
	// 不存在的详情
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/skills/999999999", nil))
	if decodeResponse(t, w)["code"].(float64) == 0 {
		t.Fatal("missing skill detail should fail")
	}

	// 创建校验失败（非法 slug）
	w = postJSON(t, r, "/skills", map[string]interface{}{
		"name": "Bad Slug", "slug": "Bad Slug!", "instructions": "step",
	})
	if decodeResponse(t, w)["code"].(float64) == 0 {
		t.Fatalf("invalid slug should fail: %s", w.Body.String())
	}
	// 创建成功
	w = postJSON(t, r, "/skills", map[string]interface{}{
		"name": "管理端测试技能" + suffix, "slug": slug1, "description": "desc",
		"instructions": "# 步骤\n1. 查询数据", "triggers": "测试,管理", "tools": "blog_list_articles,ops_overview", "enabled": true,
	})
	createResp := decodeResponse(t, w)
	if createResp["code"].(float64) != 0 {
		t.Fatalf("create skill failed: %s", w.Body.String())
	}
	created := createResp["data"].(map[string]interface{})
	id1 := int64(created["id"].(float64))
	if created["builtin"] != false || created["enabled"] != true || created["version"].(float64) != 1 {
		t.Fatalf("unexpected created skill: %s", w.Body.String())
	}
	// slug 重复
	w = postJSON(t, r, "/skills", map[string]interface{}{
		"name": "重复", "slug": slug1, "instructions": "step",
	})
	if decodeResponse(t, w)["code"].(float64) == 0 || !strings.Contains(w.Body.String(), "已存在") {
		t.Fatalf("duplicate slug should fail: %s", w.Body.String())
	}

	// 创建第二个自定义 skill
	w = postJSON(t, r, "/skills", map[string]interface{}{
		"name": "第二个技能" + suffix, "slug": slug2, "instructions": "step2", "enabled": false,
	})
	create2 := decodeResponse(t, w)
	if create2["code"].(float64) != 0 {
		t.Fatalf("create second skill failed: %s", w.Body.String())
	}
	id2 := int64(create2["data"].(map[string]interface{})["id"].(float64))
	if create2["data"].(map[string]interface{})["enabled"] != false {
		t.Fatal("second skill should be disabled")
	}

	// 列表筛选：自定义 + 禁用 + 关键词
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/skills/list?builtin=false&enabled=false&keyword="+slug2, nil))
	filterResp := decodeResponse(t, w)
	if filterResp["code"].(float64) != 0 {
		t.Fatalf("filter list failed: %s", w.Body.String())
	}
	filterData := filterResp["data"].(map[string]interface{})
	if filterData["total"].(float64) != 1 {
		t.Fatalf("expected exactly 1 filtered skill: %s", w.Body.String())
	}

	// 更新自定义 skill：内容变化 version+1，enabled 更新
	w = httptest.NewRecorder()
	updateBody, _ := json.Marshal(map[string]interface{}{
		"name": "管理端测试技能更新" + suffix, "slug": slug1, "description": "desc2",
		"instructions": "# 新步骤", "triggers": "新触发", "tools": "ops_overview", "enabled": false,
	})
	req = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/skills/%d", id1), bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	updResp := decodeResponse(t, w)
	if updResp["code"].(float64) != 0 {
		t.Fatalf("update skill failed: %s", w.Body.String())
	}
	upd := updResp["data"].(map[string]interface{})
	if upd["version"].(float64) != 2 || upd["enabled"] != false || upd["instructions"] != "# 新步骤" {
		t.Fatalf("unexpected update result: %s", w.Body.String())
	}
	// 更新 slug 冲突
	w = httptest.NewRecorder()
	conflictBody, _ := json.Marshal(map[string]interface{}{
		"name": "冲突", "slug": slug2, "instructions": "x",
	})
	req = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/skills/%d", id1), bytes.NewReader(conflictBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if decodeResponse(t, w)["code"].(float64) == 0 || !strings.Contains(w.Body.String(), "已存在") {
		t.Fatalf("update to duplicate slug should fail: %s", w.Body.String())
	}
	// 内置 Skill 不允许编辑
	w = httptest.NewRecorder()
	builtinUpdate, _ := json.Marshal(map[string]interface{}{
		"name": "改内置", "slug": "blog-publish-ingest", "instructions": "hack",
	})
	req = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/skills/%d", builtinID), bytes.NewReader(builtinUpdate))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if decodeResponse(t, w)["code"].(float64) == 0 || !strings.Contains(w.Body.String(), "内置") {
		t.Fatalf("builtin update should fail: %s", w.Body.String())
	}
	// 启用状态切换
	w = putJSON(t, r, fmt.Sprintf("/skills/%d/status", id1), map[string]interface{}{"enabled": true})
	statusResp := decodeResponse(t, w)
	if statusResp["code"].(float64) != 0 || statusResp["data"].(map[string]interface{})["enabled"] != true {
		t.Fatalf("status toggle failed: %s", w.Body.String())
	}
	// 内置 Skill 可以启停
	w = putJSON(t, r, fmt.Sprintf("/skills/%d/status", builtinID), map[string]interface{}{"enabled": false})
	if decodeResponse(t, w)["code"].(float64) != 0 {
		t.Fatalf("builtin status toggle failed: %s", w.Body.String())
	}
	// 删除内置失败
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/skills/%d", builtinID), nil))
	if decodeResponse(t, w)["code"].(float64) == 0 || !strings.Contains(w.Body.String(), "内置") {
		t.Fatalf("builtin delete should fail: %s", w.Body.String())
	}
	// 删除自定义成功（硬删，可复用 slug）
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/skills/%d", id1), nil))
	if decodeResponse(t, w)["code"].(float64) != 0 {
		t.Fatalf("delete custom skill failed: %s", w.Body.String())
	}
	var softCount int64
	tx.Unscoped().Model(&domain.OpsAgentSkill{}).Where("id = ?", id1).Count(&softCount)
	if softCount != 0 {
		t.Fatal("custom skill should be hard deleted")
	}
	w = postJSON(t, r, "/skills", map[string]interface{}{
		"name": "复用 slug", "slug": slug1, "instructions": "reuse",
	})
	if decodeResponse(t, w)["code"].(float64) != 0 {
		t.Fatalf("recreate with same slug after delete should succeed: %s", w.Body.String())
	}
	_ = id2
}
