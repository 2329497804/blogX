package conf

import "fmt"

type ES struct {
	Addr     string `yaml:"addr"`
	IsHTTPS  bool   `yaml:"is_https"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

func (e *ES) URL() string {
	host := "http"
	if e.IsHTTPS {
		host = "https"
	}
	return fmt.Sprintf("%s://%s", host, e.Addr)
}
