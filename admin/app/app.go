package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"pkg/alog"
	"pkg/auth"
	"pkg/conf"
	"pkg/db"
	"pkg/middleware"
	"pkg/notify"
	"pkg/rds"
	"pkg/resp"
	"pkg/shellx"
	"runtime"
	"strings"
	"time"

	devprocess "admin/internal/dev_process"
	sysim "admin/internal/sys_im"

	"github.com/labstack/echo/v5"
	emw "github.com/labstack/echo/v5/middleware"
	"github.com/redis/go-redis/v9"
	echoSwagger "github.com/swaggo/echo-swagger/v2"
	"github.com/yitter/idgenerator-go/idgen"
)

func Start() {
	appConf := conf.App
	initID(appConf.Id)
	codes, err := initAuth(conf.Auth)
	if err != nil {
		log.Fatalf("认证通知初始化失败: %v", err)
	}
	initLog(conf.Log)
	initShellRuntime()
	initDb()
	devprocess.StartCronScheduler()
	sysim.InitDefaultRoom()

	e := echo.NewWithConfig(echo.Config{
		Logger: slog.Default(), // 与 alog 共用 logger
	})
	e.HTTPErrorHandler = func(c *echo.Context, err error) {
		if res, unwrapErr := echo.UnwrapResponse(c.Response()); unwrapErr == nil && res.Committed {
			return
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		alog.Error("❌ 异常:", err.Error())
		_ = resp.Error(c, err)
	}

	e.Pre(emw.RemoveTrailingSlashWithConfig(emw.RemoveTrailingSlashConfig{
		Skipper: func(c *echo.Context) bool {
			return strings.HasPrefix(c.Request().URL.Path, "/swagger")
		},
	}))
	e.Use(emw.Recover())
	e.Use(emw.CORSWithConfig(emw.CORSConfig{
		UnsafeAllowOriginFunc: middleware.CORSAllowOriginFunc,
		AllowMethods:          []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:          []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization, "X-Shh-Encrypted", "X-Device"},
	}))
	e.Use(emw.Secure())
	e.Use(emw.RateLimiter(emw.NewRateLimiterMemoryStore(200)))
	e.Use(emw.GzipWithConfig(emw.GzipConfig{
		Skipper: middleware.IsStreamingRoute,
	}))
	e.GET("/favicon.ico", func(c *echo.Context) error {
		return c.File("./favicon.ico")
	})
	e.GET("/metrics", func(c *echo.Context) error {
		return c.String(http.StatusOK, "OK")
	})

	initSwagger(conf.App)
	e.GET("/swagger", func(c *echo.Context) error {
		return c.Redirect(http.StatusPermanentRedirect, "/swagger/index.html")
	})
	e.GET("/swagger/", func(c *echo.Context) error {
		return c.Redirect(http.StatusPermanentRedirect, "/swagger/index.html")
	})
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	e.Static("/", "dist")

	api := e.Group("/api")
	api.Use(middleware.ApiCrypto())
	api.Static("/uploads/avatar", filepath.Join(conf.File.Local, "avatar"))
	registerRoute(api, codes)

	e.RouteNotFound("/*", func(c *echo.Context) error {
		return resp.ErrNotFound()
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	sc := echo.StartConfig{
		Address:    fmt.Sprintf(":%d", appConf.Port),
		HideBanner: true,
		// HidePort:         true,
		GracefulTimeout: 10 * time.Second,
		ListenerAddrFunc: func(addr net.Addr) {
			fmt.Println("✅ Server started on", addr.String())
		},
		BeforeServeFunc: func(s *http.Server) error {
			// handler 超时由 ContextTimeout 中间件控制；WriteTimeout=0 以支持 SSE/大文件下载
			s.WriteTimeout = 0
			s.ReadHeaderTimeout = 5 * time.Second
			s.ReadTimeout = 30 * time.Second
			s.IdleTimeout = 120 * time.Second
			return nil
		},
	}
	if err := sc.Start(ctx, e); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
	devprocess.StopCronScheduler()
}

func initID(workerID uint16) {
	options := idgen.NewIdGeneratorOptions(workerID)
	idgen.SetIdGenerator(options)
	fmt.Println("✅ ID ok!")
}

func initLog(c conf.LogConf) {
	(&alog.Opt{
		Level:      c.Level,
		StdOut:     c.StdOut,
		Filename:   c.Filename,
		MaxSize:    c.MaxSize,
		MaxAge:     c.MaxAge,
		MaxBackups: c.MaxBackups,
		LocalTime:  c.LocalTime,
		Compress:   c.Compress,
	}).Build()
	fmt.Println("✅ slog ok!")
}

func initAuth(c conf.AuthConf) (*notify.Service, error) {
	var aut auth.AuthOpt
	var client = (*redis.Client)(nil)
	c.Notify = strings.ToLower(strings.TrimSpace(c.Notify))
	if strings.EqualFold(strings.TrimSpace(c.Use), "redis") {
		client = rds.GetRds()
	}
	aut.WithStorage(client)
	codes, err := notify.Open(context.Background(), c, conf.Email, conf.SMS, client)
	if err != nil {
		return nil, err
	}
	if c.KeyPrefix != "" {
		aut.WithKeyPrefix(c.KeyPrefix)
	}
	if c.RetryCount > 0 {
		aut.WithRetryCount(c.RetryCount)
	}
	if c.RetryTime > 0 {
		aut.WithRetryTime(c.RetryTime)
	}
	if c.Timeout > 0 {
		aut.WithAccTokenTtl(int(c.Timeout))
	}
	aut.Build()
	fmt.Println("✅ auth ok! notify:", codes.Mode())
	return codes, nil
}

func initShellRuntime() {
	rt, err := shellx.Resolve()
	if err != nil {
		msg := shellx.MissingRuntimeMessage()
		fmt.Println(msg)
		alog.Error(msg, err.Error())
		return
	}

	fmt.Println("当前使用shell运行环境:", rt.ShellPath)
	alog.Info("当前使用shell运行环境", rt.ShellPath)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if runtime.GOOS == "windows" {
		version, err := rt.GitVersion(ctx)
		if err != nil {
			alog.Warn("获取git版本失败", err.Error())
			return
		}
		if version != "" {
			fmt.Println("系统当前git版本为" + version)
			alog.Info("系统当前git版本为", version)
		}
		return
	}
	version, err := rt.ShellVersion(ctx)
	if err != nil {
		alog.Warn("获取bash版本失败", err.Error())
		return
	}
	if version != "" {
		fmt.Println("系统当前bash版本为" + version)
		alog.Info("系统当前bash版本为", version)
	}
}

func initDb() {
	db.GetDb()
	db.StartBackup()
}
