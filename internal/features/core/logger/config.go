package core_logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)
//Будем получать значение из .env файла
type LoggerConfig struct{
	Level string `envconfig:"LEVEL" required:"true"`
	Folder string `envconfig:"FOLDER" required:"true"`
}

//Конструктор
func NewConfig()(LoggerConfig,error){
	var config LoggerConfig

	if err:= envconfig.Process("LOGGER",&config);err!=nil{
		return  LoggerConfig{},fmt.Errorf("process envconfig: %w",err)
	}
	return config,nil
}

//Дополнительный конструктор
func  NewConfigMust()LoggerConfig{
	config,err:=NewConfig()
	if err != nil{
		err = fmt.Errorf("get Logger config: %w",err )
		panic(err)
	}
	return config
}