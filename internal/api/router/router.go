package router

import (
    "net/http"

    "github.com/SLANGERES/sqs-go/internal/api/handler"
)

type Router struct {
    handler *handler.Handler
}

func NewRouter(h *handler.Handler) *Router {
    return &Router{
        handler: h,
    }
}

func (r *Router) RegisterRoutes() http.Handler {
    mux := http.NewServeMux()

    mux.HandleFunc("/queue/create", r.handler.CreateQueue)
    mux.HandleFunc("/queue/send", r.handler.SendToQueue)
    mux.HandleFunc("/queue/receive", r.handler.ReceiveFromQueue)
    mux.HandleFunc("/queue/delete", r.handler.DeleteMessage)
    mux.HandleFunc("/queue/dlq", r.handler.GetFromDLQ)

    return mux
}