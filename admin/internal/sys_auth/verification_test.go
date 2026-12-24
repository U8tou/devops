package sysauth_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	sysauth "admin/internal/sys_auth"
	"github.com/labstack/echo/v5"
	"github.com/yitter/idgenerator-go/idgen"
	"pkg/auth"
	"pkg/conf"
	"pkg/constx"
	"pkg/crypto"
	"pkg/db"
	"pkg/errs"
	"pkg/notify"
	"pkg/resp"
	sysauthImpl "system/impl/sys_auth"
	sysconf "system/impl/sys_conf"
	sysuserImpl "system/impl/sys_user"
	"system/model"
)

type mailbox struct{ to, code string }

func newTestEcho() *echo.Echo {
	app := echo.New()
	app.HTTPErrorHandler = func(c *echo.Context, err error) { _ = resp.Error(c, err) }
	return app
}

func serveTestRequest(app *echo.Echo, req *http.Request) (*http.Response, error) {
	recorder := httptest.NewRecorder()
	app.ServeHTTP(recorder, req)
	return recorder.Result(), nil
}

func (*mailbox) Check(context.Context) error { return nil }
func (b *mailbox) Send(_ context.Context, to, _, body string) error {
	b.to = to
	b.code = regexp.MustCompile("[0-9]{6}").FindString(body)
	return nil
}

func maskedFor(mode, recipient string) string {
	if mode == notify.Email {
		at := strings.LastIndexByte(recipient, '@')
		return recipient[:1] + "***" + recipient[at:]
	}
	digits := strings.TrimPrefix(recipient, "+")
	return "+" + strings.Repeat("*", len(digits)-4) + digits[len(digits)-4:]
}

// 用临时数据库和本地发件箱验证完整的个人注册、找回密码链路。
func TestVerificationFlow(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("db", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("db/init.sql", []byte("SELECT 1;\n"), 0600); err != nil {
		t.Fatal(err)
	}
	conf.Db.UseDb = "sqlite"
	conf.Db.Sqlite.Db = "accounts.db"
	conf.Db.MaxIdleConn = 1
	conf.Db.MaxOpenConn = 1
	idgen.SetIdGenerator(idgen.NewIdGeneratorOptions(2))
	(&auth.AuthOpt{}).WithStorage(nil).Build()
	engine := db.GetDb()
	defer engine.Close()
	oldCaptcha := conf.Auth.Captcha
	conf.Auth.Captcha = true
	defer func() { conf.Auth.Captcha = oldCaptcha }()

	captchaApp := newTestEcho()
	captchaApp.GET("/captcha", sysauth.Captcha)
	captchaReq := httptest.NewRequest("GET", "/captcha", nil)
	captchaResult, err := serveTestRequest(captchaApp, captchaReq)
	if err != nil {
		t.Fatal(err)
	}
	defer captchaResult.Body.Close()
	var captchaBody resp.MyResp
	if err = json.NewDecoder(captchaResult.Body).Decode(&captchaBody); err != nil {
		t.Fatal(err)
	}
	captchaData, ok := captchaBody.Data.(map[string]any)
	if !ok || captchaData["enabled"] != true {
		t.Fatal("captcha setting was not returned")
	}
	captchaImage, _ := captchaData["image"].(string)
	captchaId, _ := captchaData["codeId"].(string)
	header, encodedImage, ok := strings.Cut(captchaImage, ",")
	if !ok || captchaId == "" {
		t.Fatal("captcha image or ID missing")
	}
	if header != "data:image/png;base64" {
		t.Fatal("captcha was not rendered as a raster image")
	}
	imageBytes, err := base64.StdEncoding.DecodeString(encodedImage)
	if err != nil {
		t.Fatal("invalid captcha image", err)
	}
	captchaImageData, err := png.Decode(bytes.NewReader(imageBytes))
	if err != nil || captchaImageData.Bounds().Dx() != 220 || captchaImageData.Bounds().Dy() != 64 {
		t.Fatal("captcha image could not be decoded", err)
	}
	for _, mode := range []string{notify.None, notify.Email, notify.SMS} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			box := new(mailbox)
			handlers := func() sysauth.Verification {
				var service *notify.Service
				var err error
				if mode == notify.None {
					service, err = notify.Open(ctx, conf.AuthConf{}, conf.EmailConf{}, conf.SMSConf{}, nil)
				} else {
					service, err = notify.New(ctx, mode, box, "test", nil)
				}
				if err != nil {
					t.Fatal(err)
				}
				return sysauth.Verification{Codes: service}
			}
			prepare := func() *echo.Echo {
				app := newTestEcho()
				v := handlers()
				app.POST("/login", sysauth.Login)
				app.POST("/register", v.Register)
				app.POST("/send", v.SendCode)
				app.POST("/reset", v.ResetPassword)
				return app
			}
			app := prepare()
			type payload = map[string]string
			post := func(path string, data any, success bool) resp.MyResp {
				t.Helper()
				raw, err := json.Marshal(data)
				if err != nil {
					t.Fatal(err)
				}
				req := httptest.NewRequest("POST", path, bytes.NewReader(raw))
				req.Header.Set("Content-Type", "application/json")
				res, err := serveTestRequest(app, req)
				if err != nil {
					t.Fatal(err)
				}
				defer res.Body.Close()
				var body resp.MyResp
				if err = json.NewDecoder(res.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if (body.Code == 200) != success || res.StatusCode >= 500 || body.Code == 500000 || body.Code == 500100 {
					t.Fatalf("%s: success=%t, code=%d msg=%s", path, success, body.Code, body.Msg)
				}
				return body
			}
			assertMaskedRecipient := func(body resp.MyResp, want string) {
				t.Helper()
				data, ok := body.Data.(map[string]any)
				if !ok || data["maskedRecipient"] != want {
					t.Fatalf("masked recipient = %#v, want %q", body.Data, want)
				}
			}
			loginResult := post("/login", payload{"userName": "captcha-test", "password": "secret-pass"}, false)
			if loginResult.Msg != "请填写图形验证码" {
				t.Fatalf("login without a captcha was not rejected: %s", loginResult.Msg)
			}
			wrongCodeID, err := auth.SetCodeValue(ctx, "1234")
			if err != nil {
				t.Fatal("store login captcha", err)
			}
			wrongLengthCodeResult := post("/login", payload{
				"userName": "captcha-test", "password": "secret-pass", "codeId": wrongCodeID, "code": "12345",
			}, false)
			if wrongLengthCodeResult.Msg != errs.ERR_LOGIN_VERIFY.Msg {
				t.Fatalf("login with a captcha of the wrong length was not rejected: %s", wrongLengthCodeResult.Msg)
			}
			wrongCodeResult := post("/login", payload{
				"userName": "captcha-test", "password": "secret-pass", "codeId": wrongCodeID, "code": "6543",
			}, false)
			if wrongCodeResult.Msg != errs.ERR_LOGIN_VERIFY.Msg {
				t.Fatalf("wrong login captcha was not rejected: %s", wrongCodeResult.Msg)
			}
			name := "test" + mode
			mail, phone := name+"@example.com", "13800138000"
			phoneArea := "+86"
			contact, destination := mail, mail
			if mode == notify.SMS {
				phoneArea, phone = "+1", "4155552671"
				contact, destination = phoneArea+phone, phoneArea+phone
			}
			signup := payload{"userName": name, "email": mail, "phone": phone, "password": "initial-pass"}
			if mode == notify.SMS {
				signup["phoneArea"] = phoneArea
			}
			send := payload{"userName": name, "purpose": notify.Register, "contact": contact}
			reset := payload{"userName": name, "newPassword": "changed-pass", "code": "111111"}
			setRegistration := func(enabled bool) {
				t.Helper()
				if err := sysconf.SetAllowRegister(ctx, enabled, 45); err != nil {
					t.Fatal(err)
				}
			}
			setRegistration(false)
			const closed = "当前未开放用户注册，请联系管理员"
			if post("/send", send, false).Msg != closed || post("/register", signup, false).Msg != closed || box.to != "" {
				t.Fatal("closed registration must reject both sending codes and creating accounts")
			}
			setRegistration(true)
			if mode == notify.None {
				post("/send", send, false)
				post("/reset", reset, false)
			} else {
				post("/register", signup, false)
				sendResp := post("/send", send, true)
				assertMaskedRecipient(sendResp, maskedFor(mode, destination))
				if box.to != destination || len(box.code) != 6 {
					t.Fatal("verification was not delivered to the right address")
				}
				signup["code"] = box.code
				setRegistration(false)
				if post("/register", signup, false).Msg != closed {
					t.Fatal("closing registration must also block previously issued codes")
				}
				setRegistration(true)
				signup["userName"] = "unrelated"
				post("/register", signup, false)
				signup["userName"] = name
			}
			post("/register", signup, true)
			readUser := func() model.SysUser {
				var row model.SysUser
				if found, err := engine.Where("user_name = ?", name).Get(&row); err != nil || !found {
					t.Fatal("account not found", err)
				}
				return row
			}
			user := readUser()
			if user.Email != mail || user.PhoneArea != phoneArea || user.Phone != phone || !crypto.CheckPasswordHash("initial-pass", user.Password) {
				t.Fatal("registration not persisted")
			}
			if mode != notify.None {
				if user.Status != 1 {
					t.Fatalf("new account status = %d, want active account pending role review", user.Status)
				}
				login := func() error {
					oldCaptchaEnabled := conf.Auth.Captcha
					conf.Auth.Captcha = false
					defer func() { conf.Auth.Captcha = oldCaptchaEnabled }()
					_, err := sysauthImpl.Impl().Login(ctx, &model.LoginReq{UserName: name, Password: "initial-pass"})
					return err
				}
				loginErr := login()
				if loginErr == nil || !strings.Contains(loginErr.Error(), "该账号正在等待管理员审核，审核通过后才能登录") {
					t.Fatalf("login without an assigned role should wait for review, got %v", loginErr)
				}
				if mode == notify.Email {
					role := model.SysRole{Id: idgen.NextId(), Name: "审核角色", Role: "review_" + mode}
					if _, err := engine.Insert(&role); err != nil {
						t.Fatal("create review role", err)
					}
					if _, err := sysuserImpl.Impl().AssignRole(ctx, user.Id, []int64{role.Id}); err != nil {
						t.Fatal("approve user role", err)
					}
					if err := login(); err != nil {
						t.Fatalf("approved account could not login: %v", err)
					}
				}
			}
			if mode == notify.None {
				app.POST("/profile", func(c *echo.Context) error {
					constx.SetLoginId(c, strconv.FormatInt(user.Id, 10))
					return sysauth.UpdateProfile(c)
				})
				post("/profile", payload{"address": "Shanghai"}, true)
				if got := readUser(); got.Sex != 3 || got.Address != "Shanghai" {
					t.Fatal("new profiles should default to unknown sex")
				}
				post("/profile", payload{"address": ""}, true)
				if got := readUser(); got.Address != "" || got.Sex != 3 {
					t.Fatal("an empty address should clear the saved value")
				}
				post("/profile", map[string]any{"sex": 2, "address": "Beijing"}, true)
				post("/profile", map[string]int{"sex": 3}, true)
				if got := readUser(); got.Address != "Beijing" || got.Sex != 3 {
					t.Fatal("selecting unknown sex should preserve an omitted address")
				}
				return
			}
			reset["code"] = box.code
			post("/reset", reset, false)
			// 独立的时段，避免测试等待发码冷却。账号仍在同一个临时数据库中。
			app = prepare()
			*box = mailbox{}
			send["purpose"] = notify.Reset
			setRegistration(false)
			delete(send, "contact")
			unknownUserResponse := post("/send", payload{"userName": "missing-" + mode, "purpose": notify.Reset}, false)
			if unknownUserResponse.Msg != "系统不存在该用户" {
				t.Fatalf("unknown recovery account message = %q", unknownUserResponse.Msg)
			}
			if box.to != "" || box.code != "" {
				t.Fatal("verification was sent for a missing recovery account")
			}
			contactField, contactValue, contactName := "email", mail, "邮箱"
			if mode == notify.SMS {
				contactField, contactValue, contactName = "phone", phone, "手机号"
			}
			unavailableMessage := "该账号未绑定" + contactName + "或已被停用，无法进行操作，请联系管理员"
			if _, err := engine.ID(user.Id).Cols("status").Update(&model.SysUser{Status: 2}); err != nil {
				t.Fatal("disable recovery account", err)
			}
			disabledUserResponse := post("/send", send, false)
			if disabledUserResponse.Msg != unavailableMessage {
				t.Fatalf("disabled recovery account message = %q", disabledUserResponse.Msg)
			}
			if box.to != "" || box.code != "" {
				t.Fatal("verification was sent for a disabled account")
			}
			if _, err := engine.ID(user.Id).Cols("status").Update(&model.SysUser{Status: 1}); err != nil {
				t.Fatal("enable recovery account", err)
			}
			if _, err := engine.ID(user.Id).Cols(contactField).Update(&model.SysUser{}); err != nil {
				t.Fatal("clear recovery contact", err)
			}
			unboundContactResponse := post("/send", send, false)
			if unboundContactResponse.Msg != unavailableMessage {
				t.Fatalf("unbound recovery contact message = %q", unboundContactResponse.Msg)
			}
			if box.to != "" || box.code != "" {
				t.Fatal("verification was sent without a bound contact")
			}
			if _, err := engine.ID(user.Id).Cols(contactField).Update(&model.SysUser{Email: contactValue, Phone: contactValue}); err != nil {
				t.Fatal("restore recovery contact", err)
			}
			initialRecoveryResp := post("/send", send, true)
			assertMaskedRecipient(initialRecoveryResp, maskedFor(mode, destination))
			if box.to != destination || len(box.code) != 6 {
				t.Fatal("recovery message not delivered")
			}
			post("/send", send, false)
			id := strconv.FormatInt(user.Id, 10)
			tokens := auth.GetToken(ctx, id, "web")
			if auth.CheckToken(ctx, "web", tokens.AccessToken) != id {
				t.Fatal("login setup")
			}
			oldCode := box.code
			updatedDestination := ""
			if mode == notify.Email {
				updatedDestination = "updated-" + mail
				if _, err := engine.ID(user.Id).Cols("email").Update(&model.SysUser{Email: updatedDestination}); err != nil {
					t.Fatal("update bound email", err)
				}
			} else {
				updatedDestination = phoneArea + "4155552672"
				if _, err := engine.ID(user.Id).Cols("phone").Update(&model.SysUser{Phone: "4155552672"}); err != nil {
					t.Fatal("update bound phone", err)
				}
			}
			reset["code"] = oldCode
			post("/reset", reset, false)
			// 旧客户端即使伪造了其他邮箱或手机号，后端仍向账号最新绑定的地址发送。
			send["contact"] = "attacker@example.com"
			updatedRecoveryResp := post("/send", send, true)
			assertMaskedRecipient(updatedRecoveryResp, maskedFor(mode, updatedDestination))
			if box.to != updatedDestination || len(box.code) != 6 {
				t.Fatal("recovery message did not use the account's latest bound contact")
			}
			reset["code"] = box.code
			post("/reset", reset, true)
			if !crypto.CheckPasswordHash("changed-pass", readUser().Password) {
				t.Fatal("password not updated")
			}
			if auth.CheckToken(ctx, "web", tokens.AccessToken) != "" || auth.CheckRefreshToken(ctx, "web", tokens.RefreshToken) != "" {
				t.Fatal("old tokens still work")
			}
			if auth.CheckToken(ctx, "web", auth.GetToken(ctx, id, "web").AccessToken) != id {
				t.Fatal("new login failed")
			}
			reset["newPassword"] = "another-pass"
			post("/reset", reset, false)
		})
	}
}
