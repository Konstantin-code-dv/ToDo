package core_http_response

import (
	core_logger "Golang-todo/internal/features/core/logger"
	"encoding/json"
	"fmt"
	"net/http"

	"go.uber.org/zap"
)


type HTTPResponseHandler struct{
	//так как нужно залогировать - добавим логер
	log *core_logger.Logger
	//Нужно писать ответ - добавим ResponseWriter
	rw http.ResponseWriter

}
//Конструктор
func NewHTTPResponseHandler(log *core_logger.Logger,rw http.ResponseWriter)*HTTPResponseHandler{
	return &HTTPResponseHandler{
		log: log,
		rw:rw,
	}
}


//Метод для отправки сообщения в случае паники
func (h *HTTPResponseHandler)PanicResponse(p any,msg string){
	statusCode :=http.StatusInternalServerError
	err := fmt.Errorf("unexpected panic %v",p)

	h.log.Error(msg,zap.Error(err))//Логируем панику
	
	h.rw.WriteHeader(statusCode)//в тело ответа кладу статус код

	//Теперь в json формате мне нужно отдать информацию о ошибке
	response :=map[string]string{
		"message":msg,
		"error": err.Error(),
	}
	if err:=json.NewEncoder(h.rw).Encode(response);err!=nil{
		h.log.Error("Write HTTP response",zap.Error(err))
	}
}