package config

type ConfigItem struct {
	Name         string `json:"name"`
	DefaultValue string `json:"default_value"`
}

type Config []ConfigItem

func (c Config) Get(name string) string {
	for _, item := range c {
		if item.Name == name {
			return item.DefaultValue
		}
	}

	return ""
}
