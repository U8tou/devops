package db

import (
	devopsmodel "devops/model"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"pkg/conf"
	"strings"
	"sync"
	"system/model"
	"time"

	_ "github.com/glebarez/sqlite"
	mysql "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"

	"xorm.io/xorm"
	xlog "xorm.io/xorm/log"
)

var (
	engine     *xorm.Engine
	engineOnce sync.Once
)

func GetDb() *xorm.Engine {
	engineOnce.Do(func() {
		engine = newEngine()
	})
	return engine
}

func newEngine() *xorm.Engine {
	cfg := conf.Db
	var eng *xorm.Engine
	var err error

	switch cfg.UseDb {
	case "sqlite":
		rootDir, err := os.Getwd()
		if err != nil {
			panic("failed to get working directory: " + err.Error())
		}
		dbPath := filepath.Join(rootDir, "db", cfg.Sqlite.Db)
		eng, err = xorm.NewEngine("sqlite", dbPath)
	case "mysql":
		dsn := (&mysql.Config{
			User:                 cfg.Mysql.User,
			Passwd:               cfg.Mysql.Pwd,
			Net:                  "tcp",
			Addr:                 fmt.Sprintf("%s:%d", cfg.Mysql.Addr, cfg.Mysql.Port),
			DBName:               mysqlDBName(cfg.Mysql.Db),
			Params:               mysqlDSNParams(cfg.Mysql.Db),
			AllowNativePasswords: true,
			ParseTime:            true,
			Loc:                  time.Local,
		}).FormatDSN()
		eng, err = xorm.NewEngine("mysql", dsn)
	case "pgsql":
		q := url.Values{}
		sslMode := strings.TrimSpace(cfg.Pgsql.SSLMode)
		if sslMode == "" {
			sslMode = "disable"
		}
		q.Set("sslmode", sslMode)
		q.Set("TimeZone", "Asia/Shanghai")
		u := &url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(cfg.Pgsql.User, cfg.Pgsql.Pwd),
			Host:     net.JoinHostPort(cfg.Pgsql.Addr, fmt.Sprintf("%d", cfg.Pgsql.Port)),
			Path:     "/" + cfg.Pgsql.Db,
			RawQuery: q.Encode(),
		}
		eng, err = xorm.NewEngine("postgres", u.String())
	default:
		panic("unsupported database type: " + cfg.UseDb)
	}

	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	eng.SetMaxIdleConns(cfg.MaxIdleConn)
	eng.SetMaxOpenConns(cfg.MaxOpenConn)
	connMaxLifetime := cfg.ConnMaxLifetime
	if connMaxLifetime <= 0 {
		connMaxLifetime = 60
	}
	eng.SetConnMaxLifetime(time.Duration(connMaxLifetime) * time.Second)
	eng.ShowSQL(cfg.ShowSQL)
	eng.Logger().SetLevel(xlog.LogLevel(cfg.LogLevel))

	if err = syncTables(eng); err != nil {
		panic("failed to sync tables: " + err.Error())
	}
	if err = InitData(eng); err != nil {
		panic("failed to init data: " + err.Error())
	}

	fmt.Println("database", cfg.UseDb, "ok!")
	return eng
}

func mysqlDBName(raw string) string {
	if idx := strings.Index(raw, "?"); idx >= 0 {
		return raw[:idx]
	}
	return raw
}

func mysqlDSNParams(raw string) map[string]string {
	idx := strings.Index(raw, "?")
	params := map[string]string{
		"charset": "utf8mb4",
	}
	if idx < 0 || idx == len(raw)-1 {
		return params
	}
	values, err := url.ParseQuery(raw[idx+1:])
	if err != nil {
		return params
	}
	for k, vs := range values {
		if len(vs) > 0 {
			switch strings.ToLower(k) {
			case "parsetime", "loc":
				continue
			}
			params[k] = vs[len(vs)-1]
		}
	}
	return params
}

type tableCommenter interface {
	Comment() string
}

func syncTables(eng *xorm.Engine) error {
	tables := []any{
		new(model.SysConf),
		new(model.SysUser),
		new(model.SysUserRole),
		new(model.SysUserDept),
		new(model.SysUserPost),
		new(model.SysRole),
		new(model.SysRoleMenu),
		new(model.SysRoleDept),
		new(model.SysDept),
		new(model.SysMenu),
		new(model.SysPost),
		new(devopsmodel.DevProcess),
		new(devopsmodel.DevProcessTag),
		new(devopsmodel.DevProcessTagLink),
		new(devopsmodel.DevProject),
		new(devopsmodel.DevProjectTag),
		new(devopsmodel.DevProjectTagLink),
	}
	if err := eng.Sync2(tables...); err != nil {
		return err
	}
	return syncTableComments(eng, tables)
}

func syncTableComments(eng *xorm.Engine, tables []any) error {
	driverName := eng.DriverName()
	for _, table := range tables {
		tc, ok := table.(tableCommenter)
		if !ok {
			continue
		}
		comment := tc.Comment()
		if comment == "" {
			continue
		}
		safeComment := strings.ReplaceAll(comment, "'", "''")
		tableName := eng.TableName(table)
		var sql string
		switch driverName {
		case "mysql":
			sql = fmt.Sprintf("ALTER TABLE `%s` COMMENT = '%s'", tableName, safeComment)
		case "postgres":
			sql = fmt.Sprintf("COMMENT ON TABLE \"%s\" IS '%s'", tableName, safeComment)
		default:
			continue
		}
		if _, err := eng.Exec(sql); err != nil {
			return fmt.Errorf("failed to set comment on table %s: %w", tableName, err)
		}
	}
	return nil
}

func InitData(eng *xorm.Engine) error {
	count, err := eng.Count(new(model.SysMenu))
	if err != nil {
		return err
	}
	if count > 0 {
		return ensureDynamicConfig(eng)
	}

	rootDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}
	sqlPath := filepath.Join(rootDir, "db", "init.sql")
	if _, err = eng.ImportFile(sqlPath); err != nil {
		return fmt.Errorf("failed to import %s: %w", sqlPath, err)
	}
	log.Println("database initialized")
	return ensureDynamicConfig(eng)
}

// 已初始化的数据库不会重新导入 init.sql，只补充缺失的数据，保留管理员的设置。
func ensureDynamicConfig(eng *xorm.Engine) error {
	now := time.Now().Unix()
	_, err := eng.Exec(`INSERT INTO sys_conf (id, conf, update_by, update_time)
		SELECT ?, ?, 0, ? WHERE NOT EXISTS (SELECT 1 FROM sys_conf WHERE id = ?)`,
		model.SystemConfID, `{"allowRegister":true}`, now, model.SystemConfID)
	if err != nil {
		return err
	}
	_, err = eng.Exec(`INSERT INTO sys_menu (id, pid, types, permis, remark, create_time, create_by, update_time, update_by)
		SELECT 102101112, 102101, 2, 'sys:user:config', '动态配置', ?, 1, ?, 1
		WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE permis = 'sys:user:config')`, now, now)
	return err
}
