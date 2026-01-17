package server

import (
	"encoding/json"
	"time"
)

type errDTO struct {
	ErrDTO string
	Time   time.Time
}

func(e errDTO) ToString() string{
	b, err:=json.MarshalIndent(e,"","	")
	if err != nil{
		panic("failed write err")
	}
	return string(b)
}
