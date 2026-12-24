package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"pkg/auth"
	"pkg/conf"
	"pkg/db"
	"pkg/middleware"
	"pkg/notify"
	"pkg/resp"
	"system/model"
)

func TestPublicVerificationConfigRoute(t *testing.T) {
	initSQL, err := os.ReadFile("../cmd/db/init.sql")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := os.Mkdir("db", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("db/init.sql", initSQL, 0600); err != nil {
		t.Fatal(err)
	}
	conf.Db.UseDb = "sqlite"
	conf.Db.Sqlite.Db = "config.db"
	conf.Db.MaxIdleConn, conf.Db.MaxOpenConn = 1, 1
	engine := db.GetDb()
	defer engine.Close()
	(&auth.AuthOpt{}).WithStorage(nil).Build()

	codes, err := notify.Open(context.Background(), conf.AuthConf{}, conf.EmailConf{}, conf.SMSConf{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	app := echo.New()
	app.HTTPErrorHandler = func(c *echo.Context, err error) { _ = resp.Error(c, err) }
	app.Static("/", t.TempDir())
	api := app.Group("/api")
	api.Use(middleware.ApiCrypto())
	registerRoute(api, codes)

	req := httptest.NewRequest(http.MethodGet, "/api/sys_auth/verification", nil)
	result := httptest.NewRecorder()
	app.ServeHTTP(result, req)
	if result.Code != http.StatusOK {
		t.Fatalf("verification status = %d, want %d: %s", result.Code, http.StatusOK, result.Body.String())
	}
	var body struct {
		Code int `json:"code"`
		Data struct {
			AllowRegister bool   `json:"allowRegister"`
			Notify        string `json:"notify"`
			Cooldown      int    `json:"cooldown"`
		} `json:"data"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != http.StatusOK || !body.Data.AllowRegister || body.Data.Notify != notify.None || body.Data.Cooldown != int(notify.Cooldown.Seconds()) {
		t.Fatalf("unexpected verification response: %+v", body)
	}

	// 模拟升级已有菜单、尚无动态配置的数据库。
	if _, err := engine.ID(model.SystemConfID).Delete(&model.SysConf{}); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Where("permis = ?", "sys:user:config").Delete(&model.SysMenu{}); err != nil {
		t.Fatal(err)
	}
	if err := db.InitData(engine); err != nil {
		t.Fatal(err)
	}
	if count, err := engine.Where("permis = ?", "sys:user:config").Count(&model.SysMenu{}); err != nil || count != 1 {
		t.Fatalf("config permissions after upgrade = %d, err = %v", count, err)
	}
	if _, err := engine.Exec(`UPDATE sys_conf SET conf = '{"other":{"value":1}}' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	edit := func(token, data string, want int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPut, "/api/sys_conf/edit", strings.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", token)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		var res resp.MyResp
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || res.Code != want {
			t.Fatalf("expected code %d, got %s", want, rec.Body.String())
		}
	}
	const disable = `{"allowRegister":false,"updateBy":99}`
	edit("", disable, 401)
	ctx := t.Context()
	token := auth.GetToken(ctx, "45", "web").AccessToken
	edit(token, disable, 403)
	if err := auth.SetPermis(ctx, "45", []string{"sys:user:config"}); err != nil {
		t.Fatal(err)
	}
	edit(token, `{}`, 500101)
	before := time.Now().Unix()
	edit(token, disable, 200)
	if err := db.InitData(engine); err != nil {
		t.Fatal(err)
	}
	var row model.SysConf
	if ok, err := engine.ID(model.SystemConfID).Get(&row); err != nil || !ok || row.UpdateBy != 45 || row.UpdateTime < before || !strings.Contains(row.Conf, `"other":{"value":1}`) {
		t.Fatalf("unexpected persisted settings: %+v, err = %v", row, err)
	}
	result = httptest.NewRecorder()
	app.ServeHTTP(result, httptest.NewRequest(http.MethodGet, "/api/sys_auth/verification", nil))
	if err := json.Unmarshal(result.Body.Bytes(), &body); err != nil || body.Code != 200 || body.Data.AllowRegister || strings.Contains(result.Body.String(), "other") {
		t.Fatalf("unexpected public settings after disabling registration: %s", result.Body.String())
	}
}
