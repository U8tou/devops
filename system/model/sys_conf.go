package model

const SystemConfID int64 = 1

// SysConf 保存全局动态配置，conf 为 JSON 对象。
type SysConf struct {
	Id         int64  `xorm:"pk notnull comment('ID')"`
	Conf       string `xorm:"text notnull comment('动态配置 JSON')"`
	UpdateBy   int64  `xorm:"notnull comment('更新者ID')"`
	UpdateTime int64  `xorm:"updated notnull comment('更新时间')"`
}

func (*SysConf) Comment() string {
	return "系统动态配置"
}
