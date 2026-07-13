package handler

import (
	"encoding/json"
	"net/http"

	"github.com/SLANGERES/sqs-go/internal/api/schema"
	"github.com/SLANGERES/sqs-go/internal/queue"
	"github.com/SLANGERES/sqs-go/internal/util/jwt"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
    queue queue.RedisQueue
}
var validate = validator.New()

func NewHandler(queue *queue.RedisQueue) *Handler {
    return &Handler{
        queue:*queue,
    }
}

func (h *Handler) CreateQueue(w http.ResponseWriter, r *http.Request) {
	var queueBody schema.CreateQueueSchema

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&queueBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   "Invalid request body",
		})
		return
	}

	// Validate
	if err := validate.Struct(queueBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// Create queue
	ok, err := h.queue.CreateRedisQueue(
		queueBody.Name,
		queueBody.Email,
	)
	if  !ok{
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
    //jwt token
    token,err:=jwt.CreateToken(queueBody.Name,queueBody.Email)
    if err!=nil{
        w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   err.Error(),
		})
		return
    }
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"message": "Queue created Successfully",
        "token":token,
	})
}

func (h *Handler) SendToQueue(w http.ResponseWriter, r *http.Request) {
    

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