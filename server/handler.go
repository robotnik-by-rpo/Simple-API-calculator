package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// Handler структура
type HTTPsample struct {
	httpHandler *sample
}


func NewHttpSample() HTTPsample{
	sample := sample{}
	return HTTPsample{httpHandler: &sample}

}

//Стркутура для результирующего json
type ResSample struct{
	Result float64
}

func(h *HTTPsample) handlerOperation(w http.ResponseWriter,r *http.Request){
	var sampleDTO sample
	if err := json.NewDecoder(r.Body).Decode(&sampleDTO); err != nil{
		errDTO := errDTO{
			ErrDTO: err.Error(),
			Time: time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}
	vars := mux.Vars(r)
	operation  := vars["operation"]
	
	var finalResult ResSample
	switch operation{
	case "sum":
		finalResult = sampleDTO.sum()
	case "div":
		finalResult = sampleDTO.div()
	case "mul":
		finalResult = sampleDTO.mul()
	case "deg":
		finalResult = sampleDTO.deg()
	case "subt":
		finalResult = sampleDTO.subt()
	default:
		http.Error(w,errors.New("Wrong pattern").Error(),http.StatusInternalServerError)
		return
	}

	b, err := json.MarshalIndent(finalResult, "", "	")
	if err != nil{
		panic("failed result")
	}

	w.WriteHeader(http.StatusOK)
	if _, err:= w.Write(b); err != nil{
		fmt.Println("failed")
		return
	}

}




