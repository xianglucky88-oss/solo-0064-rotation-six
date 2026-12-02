package workbench

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

func duelToken(r *http.Request) string {
	if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	return strings.TrimSpace(r.Header.Get("X-Duel-Token"))
}

func decodeDuel(w http.ResponseWriter, r *http.Request, into any) bool {
	body := http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		reply(w, http.StatusBadRequest, map[string]string{"error": "无效请求：" + err.Error()})
		return false
	}
	if decoder.Decode(new(any)) != io.EOF {
		reply(w, http.StatusBadRequest, map[string]string{"error": "请求必须只有一个 JSON 对象"})
		return false
	}
	return true
}

func duelError(w http.ResponseWriter, err error) {
	status := http.StatusUnprocessableEntity
	switch {
	case errors.Is(err, errDuelNotFound):
		status = http.StatusNotFound
	case errors.Is(err, errDuelToken), errors.Is(err, errDuelSeatTaken):
		status = http.StatusForbidden
	case errors.Is(err, errDuelBall), errors.Is(err, errDuelVersion):
		status = http.StatusConflict
	case errors.Is(err, errDuelFinished):
		status = http.StatusGone
	}
	reply(w, status, map[string]string{"error": err.Error()})
}

func (d *duel) authorized(r *http.Request) (string, error) {
	role, ok := d.roleFor(duelToken(r))
	if !ok {
		return "", errDuelToken
	}
	return role, nil
}

func duelCreateHTTP(w http.ResponseWriter, r *http.Request) {
	var cfg duelConfig
	if !decodeDuel(w, r, &cfg) {
		return
	}
	d, token, err := createDuel(cfg)
	if err != nil {
		duelError(w, err)
		return
	}
	role, _ := d.roleFor(token)
	reply(w, http.StatusCreated, map[string]any{"id": d.id, "token": token, "role": role, "view": d.view(role)})
}

func duelJoinHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d, err := findDuel(id)
	if err != nil {
		duelError(w, err)
		return
	}
	var in struct {
		Role string `json:"role"`
	}
	if !decodeDuel(w, r, &in) {
		return
	}
	token, err := d.join(in.Role)
	if err != nil {
		duelError(w, err)
		return
	}
	role, _ := d.roleFor(token)
	reply(w, http.StatusCreated, map[string]any{"id": d.id, "token": token, "role": role, "view": d.view(role)})
}

func duelStateHTTP(w http.ResponseWriter, r *http.Request) {
	d, err := findDuel(r.PathValue("id"))
	if err != nil {
		duelError(w, err)
		return
	}
	role, err := d.authorized(r)
	if err != nil {
		duelError(w, err)
		return
	}
	reply(w, http.StatusOK, d.view(role))
}

type duelPickHTTP struct {
	Ball    int    `json:"ball"`
	Version int    `json:"version"`
	Receive string `json:"receive"`
	Attack  string `json:"attack"`
	Block   string `json:"block"`
}

func duelPickHandler(w http.ResponseWriter, r *http.Request) {
	d, err := findDuel(r.PathValue("id"))
	if err != nil {
		duelError(w, err)
		return
	}
	role, err := d.authorized(r)
	if err != nil {
		duelError(w, err)
		return
	}
	var in duelPickHTTP
	if !decodeDuel(w, r, &in) {
		return
	}
	if in.Ball == 0 || in.Ball < 1 {
		reply(w, http.StatusBadRequest, map[string]string{"error": "球号无效"})
		return
	}
	view, err := d.setPickForBall(role, in.Ball, duelPick{Version: in.Version, Receive: in.Receive, Attack: in.Attack, Block: in.Block})
	if err != nil {
		duelError(w, err)
		return
	}
	reply(w, http.StatusOK, view)
}

type duelConfirmHTTP struct {
	Ball    int `json:"ball"`
	Version int `json:"version"`
}

func duelConfirmHandler(w http.ResponseWriter, r *http.Request) {
	d, err := findDuel(r.PathValue("id"))
	if err != nil {
		duelError(w, err)
		return
	}
	role, err := d.authorized(r)
	if err != nil {
		duelError(w, err)
		return
	}
	var in duelConfirmHTTP
	if !decodeDuel(w, r, &in) {
		return
	}
	view, err := d.confirm(role, in.Ball, in.Version)
	if err != nil {
		duelError(w, err)
		return
	}
	reply(w, http.StatusOK, view)
}

type duelBallHTTP struct {
	Ball int `json:"ball"`
}

func duelWithdrawHandler(w http.ResponseWriter, r *http.Request) {
	d, err := findDuel(r.PathValue("id"))
	if err != nil {
		duelError(w, err)
		return
	}
	role, err := d.authorized(r)
	if err != nil {
		duelError(w, err)
		return
	}
	var in duelBallHTTP
	if !decodeDuel(w, r, &in) {
		return
	}
	view, err := d.withdraw(role, in.Ball)
	if err != nil {
		duelError(w, err)
		return
	}
	reply(w, http.StatusOK, view)
}
