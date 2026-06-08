package core_http_middleware

import (
	core_logger "Golang-todo/internal/features/core/logger"
	"context"
	"net/http"

	"github.com/google/uuid"
	"go.uber.org/zap"
)



const (
	requestIDHeader = "X-Request-ID"
)
//Это общbq мидлвэре,которую мы посути ожидаем во всех наших http хендлерах,он будет навешан на все наши хендлеры для получения requestID
func RequestID()Middleware{
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get("X-Request-ID")
			if requestID ==""{
				requestID = uuid.NewString()
			}

			//Запишем в теле запроса и в теле ответа
			r.Header.Set(requestIDHeader,requestID)
			w.Header().Set(requestIDHeader ,requestID)

			next.ServeHTTP(w,r)
		})

	}
}
//Middleware для логирования в наш логгер+добавим нужные нам поля и передадим через контекст
func Logger(log *core_logger.Logger)Middleware{
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(requestIDHeader)

			//Какие поля будут у нас в логере автоматически при любом уровне(requestID,URL)
			l:=log.With(
				zap.String("request_id",requestID),
				zap.String("URL",r.URL.String()),
			)
			//Для того чтобы передать из middleware в http обработчик - через контекст
			ctx :=context.WithValue(r.Context(),"log",l)

			//Теперь вызываю следобработчик и в передаю этот контекст в запросе
			next.ServeHTTP(w,r.WithContext(ctx))

		})
	}
}
//Middleware для отлавливания ошибок и паник в каждом нашем httpHundler
func Panic()Middleware{
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func(){
				
			}()
		})
	}
}
