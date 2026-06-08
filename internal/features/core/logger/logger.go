package core_logger

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct{
	*zap.Logger
	file os.File
}

//Конструктор логгера
func NewLogger(config LoggerConfig)(*Logger,error){
	zapLvl := zap.NewAtomicLevel()
	if err := zapLvl.UnmarshalText([]byte(config.Level));err!=nil{
		return nil,fmt.Errorf("unmarshal log level: %w",err)
	}
	
	if err := os.MkdirAll(config.Folder,0755);err!=nil{
		return nil,fmt.Errorf("mkdir log folder: %w",err)
	}

	//Создадим временую метку для файла
	timestamp:= time.Now().UTC().Format("2006-01-02T15-04-05.0000")
	//Теперь название самого файла+время создание - это будет путь до файла
	logFilePath := filepath.Join(
		config.Folder,
		fmt.Sprintf("%s",timestamp),
	)
	//Теперь открываем  сам файл
	logfile,err := os.OpenFile(logFilePath,os.O_CREATE|os.O_WRONLY,0644)
	if err != nil{
		return nil,fmt.Errorf("log file: %w",err)
	}
	//Если все хорошо то создаем Конфиг
	zapConfig := zap.NewDevelopmentEncoderConfig()
	//Задаем формат времени записей в нашем файле
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02T15:04:05.000000")

	zapEncoder :=zapcore.NewConsoleEncoder(zapConfig)

	//Создадим одно ядро в котором будем писать и в консоль и в файл
	core := zapcore.NewTee(
		zapcore.NewCore(zapEncoder,zapcore.AddSync(os.Stdout),zapLvl),
		zapcore.NewCore(zapEncoder,zapcore.AddSync(logfile),zapLvl),
	)
	zapLogger := zap.New(core,zap.AddCaller())

	return &Logger{
		Logger: zapLogger,
		file: *logfile,
	},nil

}
//Переопределяем метод логера - для возврата нашего логера
func(l*Logger)With(field ...zap.Field)*Logger{
	return &Logger{
		Logger: l.Logger.With(field...),
		file: l.file,
	}
}

//Дополнительная функция закрытия файла
func(l *Logger)Close(){
	if err :=l.file.Close();err !=nil{
		fmt.Println("faled to close application logger:",err)
	}
}