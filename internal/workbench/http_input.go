package workbench

import (
	"net/http"
)

func runHTTP(w http.ResponseWriter, r *http.Request) {
	var req request
	if !decodeStrict(w, r, &req) {
		return
	}
	out, err := run(req)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	reply(w, http.StatusOK, out)
}
