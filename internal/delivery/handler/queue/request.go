package handler

import "github.com/google/uuid"

type ClientInfoBody struct {
	Vid     string `json:"id"`
	Vdomain string `json:"domain"`
	Vpath   string `json:"path"`
}

func (r *ClientInfoBody) Id() string {
	if len(r.Vid) != 0 {
		return r.Vid
	}
	return uuid.NewString()
}
func (r *ClientInfoBody) Domain() string { return r.Vdomain }
func (r *ClientInfoBody) Path() string   { return r.Vpath }
