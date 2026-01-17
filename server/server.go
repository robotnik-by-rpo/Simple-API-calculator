package server

import(
	"github.com/gorilla/mux"
	"net/http"
	"errors"
)


//Структура для сервера
type HTTPServer struct{
	httpHandlers *HTTPsample
}

//Конструктор для сервера
func NewServer(httpHadles HTTPsample) *HTTPServer{
	return &HTTPServer{
		httpHandlers: &httpHadles,
	}
}

//Старт сервера
func(s *HTTPServer) StartServer() error{
	router := mux.NewRouter()
	router.Path("/sample/{operation}").Methods("POST").HandlerFunc(s.httpHandlers.handlerOperation)

	if err := http.ListenAndServe(":9091",router); err != nil{
		if errors.Is(err, http.ErrServerClosed){
			return nil
		}

		return err
	}

	return nil
}