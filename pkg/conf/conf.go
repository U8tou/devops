package conf

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	App          AppConf
	Auth         AuthConf
	Email        EmailConf
	SMS          SMSConf
	Log          LogConf
	Openobserver OpenobserverConf
	Db           DbConf
	Cache        CacheConf
	File         FileConf
	Devops       DevopsConf
)

type Conf struct {
	AppConf          AppConf          `yaml:"app"`
	AuthConf         AuthConf         `yaml:"auth"`
	EmailConf        EmailConf        `yaml:"email"`
	SMSConf          SMSConf          `yaml:"sms"`
	DbConf           DbConf           `yaml:"db"`
	CacheConf        CacheConf        `yaml:"cache"`
	FileConf         FileConf         `yaml:"file"`
	LogConf          LogConf          `yaml:"log"`
	OpenobserverConf OpenobserverConf `yaml:"openobserver"`
	DevopsConf       DevopsConf       `yaml:"devops"`
}

type DevopsConf struct {
	WorkspaceRoot          string `yaml:"workspaceRoot"`
	SSHKnownHostsFile      string `yaml:"sshKnownHostsFile"`
	InsecureSkipSSHHostKey bool   `yaml:"insecureSkipSSHHostKey"`
}

type AppConf struct {
	Id             uint16   `yaml:"id"`
	Name           string   `yaml:"name"`
	Doc            string   `yaml:"doc"`
	Version        string   `yaml:"version"`
	BaseUrl        string   `yaml:"baseUrl"`
	Addr           string   `yaml:"addr"`
	Port           int      `yaml:"port"`
	Env            string   `yaml:"env"`
	EncryptKey     string   `yaml:"encryptKey"`
	AllowedOrigins []string `yaml:"allowedOrigins"`
}

type AuthConf struct {
	Notify                     string   `yaml:"notify"` // none / email / sms
	Captcha                    bool     `yaml:"captcha"`
	RetryCount                 int64    `yaml:"retryCount"`
	RetryTime                  int64    `yaml:"retryTime"`
	Use                        string   `yaml:"use"`
	TokenName                  string   `yaml:"tokenName"`
	Timeout                    int64    `yaml:"timeout"`
	KeyPrefix                  string   `yaml:"keyPrefix"`
	AllowQueryToken            bool     `yaml:"allowQueryToken"`
	AllowLegacyPlaintextPasswd bool     `yaml:"allowLegacyPlaintextPassword"`
	PubUrl                     []string `yaml:"pubUrl"`
}

type LogConf struct {
	Level      string `yaml:"level"`
	StdOut     bool   `yaml:"stdOut"`
	Filename   string `yaml:"filename"`
	MaxSize    int    `yaml:"MaxSize"`
	MaxBackups int    `yaml:"MaxBackups"`
	MaxAge     int    `yaml:"MaxAge"`
	Compress   bool   `yaml:"Compress"`
	LocalTime  bool   `yaml:"LocalTime"`
}

type OpenobserverConf struct {
	BaseUrl   string `yaml:"baseUrl"`
	Streams   string `yaml:"streams"`
	Index     string `yaml:"index"`
	User      string `yaml:"user"`
	Token     string `yaml:"token"`
	Interval  int    `yaml:"interval"`
	Threshold int    `yaml:"threshold"`
}

type DbConf struct {
	MaxIdleConn     int  `yaml:"maxIdleConn"`
	MaxOpenConn     int  `yaml:"maxOpenConn"`
	ConnMaxLifetime int  `yaml:"connMaxLifetime"`
	ShowSQL         bool `yaml:"showSQL"`
	LogLevel        int  `yaml:"logLevel"`
	Backup          struct {
		Enable        bool   `yaml:"enable"`
		Cron          string `yaml:"cron"`
		Path          string `yaml:"path"`
		KeepDays      int    `yaml:"keepDays"`
		MaxSize       int    `yaml:"maxSize"`
		MaxCount      int    `yaml:"maxCount"`
		Compress      bool   `yaml:"compress"`
		Encrypt       bool   `yaml:"encrypt"`
		EncryptKey    string `yaml:"encryptKey"`
		EncryptMethod string `yaml:"encryptMethod"`
		EncryptLevel  string `yaml:"encryptLevel"`
	} `yaml:"backup"`
	UseDb  string `yaml:"useDb"`
	Sqlite struct {
		Db string `yaml:"db"`
	} `yaml:"sqlite"`
	Mysql struct {
		Db   string `yaml:"db"`
		Addr string `yaml:"addr"`
		Port int    `yaml:"port"`
		User string `yaml:"user"`
		Pwd  string `yaml:"pwd"`
	} `yaml:"mysql"`
	Pgsql struct {
		Db      string `yaml:"db"`
		Addr    string `yaml:"addr"`
		Port    int    `yaml:"port"`
		User    string `yaml:"user"`
		Pwd     string `yaml:"pwd"`
		SSLMode string `yaml:"sslMode"`
	} `yaml:"pgsql"`
}

type CacheConf struct {
	Local struct {
		Expire int `yaml:"expire"`
		Purges int `yaml:"purges"`
	} `yaml:"local"`
	Redis struct {
		Addr string `yaml:"addr"`
		Port int    `yaml:"port"`
		Pwd  string `yaml:"pwd"`
		Db   int    `yaml:"db"`
	} `yaml:"redis"`
}

type FileConf struct {
	BaseUrl string `yaml:"baseUrl"`
	Local   string `yaml:"local"`
	Oss     struct {
		Endpoint   string `yaml:"endpoint"`
		AccessKey  string `yaml:"accessKey"`
		SecretKey  string `yaml:"secretKey"`
		BucketName string `yaml:"bucketName"`
	} `yaml:"oss"`
}

func New() {
	fmt.Println("Optional startup parameters, such as:\n - go run main.go -c setting.yaml\ndefault use setting.yaml")
	confPath := flag.String("c", "setting.yaml", "config file path")
	flag.Parse()
	fmt.Println("The configuration file is " + *confPath)
	stRootDir, err := os.Getwd()
	if err != nil {
		panic("config init error: failed to get working directory: " + err.Error())
	}
	fPath, err := resolveConfigPath(stRootDir, *confPath)
	if err != nil {
		panic("config init error:" + err.Error())
	}
	file, err := os.ReadFile(fPath)
	if err != nil {
		panic("config init error:" + err.Error())
	}

	var conf Conf
	err = yaml.Unmarshal(file, &conf)
	if err != nil {
		panic("config init error:" + err.Error())
	}
	App = conf.AppConf
	Auth = conf.AuthConf
	Email = conf.EmailConf
	SMS = conf.SMSConf
	Db = conf.DbConf
	Cache = conf.CacheConf
	File = conf.FileConf
	Log = conf.LogConf
	Openobserver = conf.OpenobserverConf
	Devops = conf.DevopsConf
	applyEnvOverrides()
	fmt.Println("config ok!")
}

func resolveConfigPath(rootDir string, raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", fmt.Errorf("config path is empty")
	}
	if filepath.Ext(raw) != ".yaml" && filepath.Ext(raw) != ".yml" {
		return "", fmt.Errorf("config file must be .yaml or .yml")
	}
	if filepath.IsAbs(raw) {
		return filepath.Clean(raw), nil
	}
	return filepath.Join(rootDir, filepath.Clean(raw)), nil
}

func applyEnvOverrides() {
	overrideString("SHH_APP_ENCRYPT_KEY", &App.EncryptKey)
	overrideString("SHH_DB_MYSQL_PWD", &Db.Mysql.Pwd)
	overrideString("SHH_DB_PGSQL_PWD", &Db.Pgsql.Pwd)
	overrideString("SHH_CACHE_REDIS_PWD", &Cache.Redis.Pwd)
	overrideString("SHH_OPENOBSERVER_TOKEN", &Openobserver.Token)
	overrideString("SHH_FILE_OSS_ACCESS_KEY", &File.Oss.AccessKey)
	overrideString("SHH_FILE_OSS_SECRET_KEY", &File.Oss.SecretKey)
	overrideString("SHH_DB_BACKUP_ENCRYPT_KEY", &Db.Backup.EncryptKey)
	overrideString("SHH_DEVOPS_SSH_KNOWN_HOSTS", &Devops.SSHKnownHostsFile)
	if raw := strings.TrimSpace(os.Getenv("SHH_APP_ALLOWED_ORIGINS")); raw != "" {
		App.AllowedOrigins = splitEnvList(raw)
	}
	overrideBool("SHH_AUTH_CAPTCHA", &Auth.Captcha)
	overrideString("SHH_AUTH_NOTIFY", &Auth.Notify)
	overrideString("SHH_EMAIL_SMTP_HOST", &Email.SMTP.Host)
	overrideString("SHH_EMAIL_SMTP_USERNAME", &Email.SMTP.Username)
	overrideString("SHH_EMAIL_SMTP_PASSWORD", &Email.SMTP.Password)
	overrideString("SHH_EMAIL_SMTP_FROM", &Email.SMTP.From)
	overrideString("SHH_EMAIL_SMTP_PROXY", &Email.SMTP.Proxy)
	overrideString("SHH_SMS_PROVIDER", &SMS.Provider)
	overrideString("SHH_SMS_ACCOUNT_SID", &SMS.AccountSID)
	overrideString("SHH_SMS_AUTH_TOKEN", &SMS.AuthToken)
	overrideString("SHH_SMS_FROM", &SMS.From)
	overrideBool("SHH_AUTH_ALLOW_QUERY_TOKEN", &Auth.AllowQueryToken)
	overrideBool("SHH_AUTH_ALLOW_LEGACY_PLAINTEXT_PASSWORD", &Auth.AllowLegacyPlaintextPasswd)
	overrideBool("SHH_DEVOPS_INSECURE_SKIP_SSH_HOST_KEY", &Devops.InsecureSkipSSHHostKey)
}

func overrideString(name string, dst *string) {
	if v, ok := os.LookupEnv(name); ok {
		*dst = v
	}
}

func overrideBool(name string, dst *bool) {
	if v, ok := os.LookupEnv(name); ok {
		if parsed, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
			*dst = parsed
		}
	}
}

func splitEnvList(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}
