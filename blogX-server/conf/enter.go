package conf

type Config struct {
	Server Server `yaml:"server"`
	Log    Log    `yaml:"log"`
	DB     []DB   `yaml:"db"` // 数据库连接列表
	Jwt    Jwt    `yaml:"jwt"`
	Redis  Redis  `yaml:"redis"`
	Upload Upload `yaml:"upload"`
	Site   Site   `yaml:"site"`
	Email  Email  `yaml:"email"`
	QQ     QQ     `yaml:"qq"`
	QiNiu  QiNiu  `yaml:"qiniu"`
	AI     AI     `yaml:"ai"`
	ES     ES     `yaml:"es"`
	River  River  `yaml:"river"`
}
