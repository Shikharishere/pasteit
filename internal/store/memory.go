package store

import (
	"errors"
	"strconv"
)

type PasteRequest struct {
	Content string `json:"content" binding:"required,max=100000"`
	TTL int `json:"ttl" binding:"required"`
	MaxViews int `json:"maxViews" binding:"omitempty,min=1,max=100"`
	Password string `json:"password" binding:"omitempty"`
}

type Store struct {
	data map[string]*PasteRequest
	id int 
}

var store Store

func Init() {

	store = Store{
		data: make(map[string]*PasteRequest),
	}
}

func Add(paste PasteRequest) PasteRequest {

	if(store.data == nil) {
		Init()	
	}

	store.data[strconv.Itoa(store.id)] = &paste
	store.id++

	return paste
}

func Get(id string) (*PasteRequest, error) {

	if(store.data == nil) {
		Init()
	}
	paste := store.data[id]

	if paste == nil {
		return nil, errors.New("paste not found")
	}

	return paste, nil
}