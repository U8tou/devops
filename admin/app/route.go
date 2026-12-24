package app

import (
	devprocess "admin/internal/dev_process"
	devproject "admin/internal/dev_project"
	sysauth "admin/internal/sys_auth"
	syscommon "admin/internal/sys_common"
	sysconf "admin/internal/sys_conf"
	sysdept "admin/internal/sys_dept"
	sysim "admin/internal/sys_im"
	sysmenu "admin/internal/sys_menu"
	syspost "admin/internal/sys_post"
	sysrole "admin/internal/sys_role"
	syssse "admin/internal/sys_sse"
	sysuser "admin/internal/sys_user"
	syswebsocket "admin/internal/sys_websocket"
	m "pkg/middleware"
	"pkg/notify"
	"pkg/resp"
	"time"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v5"
)

func registerRoute(g *echo.Group, codes *notify.Service) {
	m.RegisterStreaming(g.GET("/sys_sse", syssse.Sse).Path)
	m.RegisterStreaming(g.GET("/sys_websocket", syswebsocket.Handler, wsUpgradeRequired).Path)
	m.RegisterStreaming(g.GET("/sys_im/chat", sysim.Handler, wsUpgradeRequired).Path)

	g.GET("/sys_common/get_file/:dir/:obj", syscommon.GetFile, m.Auth(), m.Oper(), m.Timeout(m.TimeoutExport))

	authG := g.Group("/sys_auth")
	verify := sysauth.Verification{Codes: codes}
	authTimeout := m.Timeout(m.DefaultTimeout)
	authG.GET("/verification", verify.Config, m.Oper(), authTimeout)
	authG.GET("/captcha", sysauth.Captcha, m.Oper(), authTimeout)
	authG.POST("/login", sysauth.Login, m.Oper(), authTimeout)
	authG.POST("/send_code", verify.SendCode, m.Oper(), m.Timeout(12*time.Second))
	authG.POST("/reset_password", verify.ResetPassword, m.Oper(), authTimeout)
	authG.POST("/register", verify.Register, m.Oper(), authTimeout)
	authG.POST("/refresh_token", sysauth.RefreshToken, m.Oper(), authTimeout)
	authG.GET("/info", sysauth.Info, m.Auth(), m.Oper(), authTimeout)
	authG.POST("/logout", sysauth.Logout, m.Auth(), m.Oper(), authTimeout)
	authG.POST("/change_password", sysauth.ChangePassword, m.Auth(), m.Oper(), authTimeout)
	authG.POST("/profile", sysauth.UpdateProfile, m.Auth(), m.Oper(), authTimeout)
	authG.POST("/avatar", sysauth.UploadAvatar, m.Auth(), m.Oper(), authTimeout)

	g.PUT("/sys_conf/edit", sysconf.Edit, m.Auth("sys:user:config"), m.Oper(), m.Timeout(m.DefaultTimeout))

	userG := g.Group("/sys_user")
	userG.GET("/list", sysuser.List, m.Auth("sys:user:list"), m.Oper())
	userG.GET("/get", sysuser.Get, m.Auth("sys:user:get"), m.Oper())
	userG.DELETE("/del", sysuser.Del, m.Auth("sys:user:del"), m.Oper())
	userG.POST("/add", sysuser.Add, m.Auth("sys:user:add"), m.Oper())
	userG.PUT("/edit", sysuser.Edit, m.Auth("sys:user:edit"), m.Oper())
	userG.POST("/reset_pwd", sysuser.ResetPassword, m.Auth("sys:user:reset_pwd"), m.Oper())
	userG.GET("/all", sysuser.All, m.Auth("sys:user:get"), m.Oper())
	userG.POST("/assign_role", sysuser.AssignRole, m.Auth("sys:user:assign_role"), m.Oper())
	userG.POST("/assign_dept", sysuser.AssignDept, m.Auth("sys:user:assign_dept"), m.Oper())
	userG.POST("/assign_post", sysuser.AssignPost, m.Auth("sys:user:assign_post"), m.Oper())
	userG.GET("/template", sysuser.Template, m.Auth("sys:user:list"), m.Oper())
	userG.GET("/export", sysuser.Export, m.Auth("sys:user:list"), m.Oper(), m.Timeout(m.TimeoutExport))
	userG.POST("/import", sysuser.Import, m.Auth("sys:user:add"), m.Oper(), m.Timeout(m.TimeoutImport))

	roleG := g.Group("/sys_role")
	roleG.Use(m.Timeout(m.DefaultTimeout))
	roleG.GET("/list", sysrole.List, m.Auth("sys:role:list"), m.Oper())
	roleG.GET("/get", sysrole.Get, m.Auth("sys:role:get"), m.Oper())
	roleG.DELETE("/del", sysrole.Del, m.Auth("sys:role:del"), m.Oper())
	roleG.POST("/add", sysrole.Add, m.Auth("sys:role:add"), m.Oper())
	roleG.PUT("/edit", sysrole.Edit, m.Auth("sys:role:edit"), m.Oper())
	roleG.GET("/all", sysrole.All, m.Auth(), m.Oper())
	roleG.POST("/assign_dept", sysrole.AssignDept, m.Auth("sys:role:assign_dept"), m.Oper())
	roleG.POST("/assign_menu", sysrole.AssignMenu, m.Auth("sys:role:assign_menu"), m.Oper())

	deptG := g.Group("/sys_dept")
	deptG.Use(m.Timeout(m.DefaultTimeout))
	deptG.GET("/list", sysdept.List, m.Auth("sys:dept:list"), m.Oper())
	deptG.GET("/get", sysdept.Get, m.Auth("sys:dept:get"), m.Oper())
	deptG.DELETE("/del", sysdept.Del, m.Auth("sys:dept:del"), m.Oper())
	deptG.POST("/add", sysdept.Add, m.Auth("sys:dept:add"), m.Oper())
	deptG.PUT("/edit", sysdept.Edit, m.Auth("sys:dept:edit"), m.Oper())
	deptG.GET("/all", sysdept.All, m.Auth(), m.Oper())

	postG := g.Group("/sys_post")
	postG.Use(m.Timeout(m.DefaultTimeout))
	postG.GET("/list", syspost.List, m.Auth("sys:post:list"), m.Oper())
	postG.GET("/get", syspost.Get, m.Auth("sys:post:get"), m.Oper())
	postG.DELETE("/del", syspost.Del, m.Auth("sys:post:del"), m.Oper())
	postG.POST("/add", syspost.Add, m.Auth("sys:post:add"), m.Oper())
	postG.PUT("/edit", syspost.Edit, m.Auth("sys:post:edit"), m.Oper())
	postG.GET("/all", syspost.All, m.Auth(), m.Oper())

	menuG := g.Group("/sys_menu")
	menuG.Use(m.Timeout(m.DefaultTimeout))
	menuG.GET("/list", sysmenu.List, m.Auth("sys:menu:list"), m.Oper())
	menuG.GET("/get", sysmenu.Get, m.Auth("sys:menu:get"), m.Oper())
	menuG.GET("/all", sysmenu.All, m.Auth(), m.Oper())

	procG := g.Group("/dev_process")
	procG.GET("/list", devprocess.List, m.Auth("dev:process:list"), m.Oper())
	procG.GET("/get", devprocess.Get, m.Auth("dev:process:get"), m.Oper())
	procG.POST("/add", devprocess.Add, m.Auth("dev:process:add"), m.Oper())
	procG.PUT("/edit", devprocess.Edit, m.Auth("dev:process:edit"), m.Oper())
	procG.PUT("/edit_flow", devprocess.EditFlow, m.Auth("dev:process:edit"), m.Oper())
	procG.PUT("/edit_env", devprocess.EditEnv, m.Auth("dev:process:edit"), m.Oper())
	procG.PUT("/set_cron_enabled", devprocess.SetCronEnabled, m.Auth("dev:process:edit"), m.Oper())
	procG.POST("/validate_node", devprocess.ValidateNode, m.Auth("dev:process:edit", "dev:process:run"), m.Oper(), m.Timeout(m.TimeoutValidate))
	m.RegisterStreaming(procG.GET("/run_stream", devprocess.RunStream, m.AuthQueryToken("dev:process:edit", "dev:process:run"), m.Oper()).Path)
	procG.POST("/run_cancel", devprocess.RunCancel, m.Auth("dev:process:edit", "dev:process:run"), m.Oper())
	procG.POST("/run", devprocess.Run, m.Auth("dev:process:edit", "dev:process:run"), m.Oper(), m.Timeout(m.TimeoutRun))
	procG.DELETE("/del", devprocess.Del, m.Auth("dev:process:del"), m.Oper())
	procG.GET("/tag/list", devprocess.TagList, m.Auth("dev:process:list", "dev:process:tag:list", "dev:process:tag:add", "dev:process:tag:edit", "dev:process:tag:del"), m.Oper())
	procG.POST("/tag/add", devprocess.TagAdd, m.Auth("dev:process:edit", "dev:process:tag:add"), m.Oper())
	procG.PUT("/tag/edit", devprocess.TagEdit, m.Auth("dev:process:edit", "dev:process:tag:edit"), m.Oper())
	procG.DELETE("/tag/del", devprocess.TagDel, m.Auth("dev:process:edit", "dev:process:tag:del"), m.Oper())

	projG := g.Group("/dev_project")
	projG.GET("/list", devproject.List, m.Auth("dev:project:list"), m.Oper())
	projG.GET("/get", devproject.Get, m.Auth("dev:project:get"), m.Oper())
	projG.POST("/add", devproject.Add, m.Auth("dev:project:add"), m.Oper())
	projG.PUT("/edit", devproject.Edit, m.Auth("dev:project:edit"), m.Oper())
	projG.PUT("/edit_mind", devproject.EditMind, m.Auth("dev:project:edit"), m.Oper(), m.Timeout(m.TimeoutEditMind))
	projG.DELETE("/del", devproject.Del, m.Auth("dev:project:del"), m.Oper())
	projG.GET("/tag/list", devproject.TagList, m.Auth("dev:project:list", "dev:project:tag:list", "dev:project:tag:add", "dev:project:tag:edit", "dev:project:tag:del"), m.Oper())
	projG.POST("/tag/add", devproject.TagAdd, m.Auth("dev:project:edit", "dev:project:tag:add"), m.Oper())
	projG.PUT("/tag/edit", devproject.TagEdit, m.Auth("dev:project:edit", "dev:project:tag:edit"), m.Oper())
	projG.DELETE("/tag/del", devproject.TagDel, m.Auth("dev:project:edit", "dev:project:tag:del"), m.Oper())
}

func wsUpgradeRequired(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if !websocket.IsWebSocketUpgrade(c.Request()) {
			return resp.ErrUpgradeRequired()
		}
		return next(c)
	}
}
