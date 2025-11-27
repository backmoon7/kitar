package core

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"imgindex/conf"
	"os"
)

func ReadConf() (c *conf.Config) {
	byteData, err := os.ReadFile("settings.yaml")
	if err != nil {
		panic(err)
	}
	c = new(conf.Config)
	err = yaml.Unmarshal(byteData, c)
	if err != nil {
		panic(fmt.Sprintf("yaml配置文件格式错误 %s", err))
	}
	fmt.Printf("读取配置文件%s成功\n", "settings.yaml")
	return
}
