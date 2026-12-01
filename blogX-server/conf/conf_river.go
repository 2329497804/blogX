package conf

import "github.com/2329497804/blogX-server/service/river_service/role"

type River struct {
	Enable   bool          `yaml:"enable"`
	ServerID uint32        `yaml:"server_id"`
	Flavor   string        `yaml:"flavor"`
	DataDir  string        `yaml:"data_dir"`
	Sources  []RiverSource `yaml:"source"`
	Rules    []role.Rule   `yaml:"rule"`
	BulkSize int           `yaml:"bulk_size"`
}

type RiverSource struct {
	Schema string   `yaml:"schema"`
	Tables []string `yaml:"tables"`
}
