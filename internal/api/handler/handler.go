package handler

import (
    "net/http"

    "github.com/redis/go-redis/v9"
)

type Handler struct {
    redis *redis.Client
}

func NewHandler(rdb *redis.Client) *Handler {
    return &Handler{
        redis: rdb,
    }
}

func (h *Handler) CreateQueue(w http.ResponseWriter, r *http.Request) {
	//create a redis queue

}

func (h *Handler) SendToQueue(w http.ResponseWriter, r *http.Request) {
	//send to redis list

}

func (h *Handler) ReceiveFromQueue(w http.ResponseWriter, r *http.Request) {
	// get from redis list
}

func (h *Handler) DeleteMessage(w http.ResponseWriter, r *http.Request) {
	// delete from redis list
}

func (h *Handler) GetFromDLQ(w http.ResponseWriter, r *http.Request) {
	//get dlq from redis 

}