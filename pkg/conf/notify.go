package conf

// 验证码只使用发信服务，不依赖收件箱。
type EmailConf struct {
	SMTP SMTPConf `yaml:"smtp"`
}

type SMTPConf struct {
	Host        string `yaml:"host"`
	Port        int    `yaml:"port"`
	Username    string `yaml:"username"`
	Password    string `yaml:"password"`
	From        string `yaml:"from"`
	Proxy       string `yaml:"proxy"`
	UseTLS      bool   `yaml:"use_tls"`
	UseSTARTTLS bool   `yaml:"use_starttls"`
}

type SMSConf struct {
	Provider   string `yaml:"provider"`
	AccountSID string `yaml:"account_sid"`
	AuthToken  string `yaml:"auth_token"`
	From       string `yaml:"from"`
}
