package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"task197-eisselect/internal/model"
)

// writeJSON 写 JSON 响应并设置状态码。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

// writeErr 把错误归一为 *model.AppError 并映射 HTTP 状态码。
func writeErr(w http.ResponseWriter, err error) {
	ae := model.AsAppError(err)
	status := http.StatusInternalServerError
	switch ae.Code {
	case model.ErrInvalidInput, model.ErrBoundaryReversed,
		model.ErrFreqNotMonotonic, model.ErrImagMissing:
		status = http.StatusBadRequest
	case model.ErrNotFound:
		status = http.StatusNotFound
	case model.ErrConflict, model.ErrDuplicateHash, model.ErrTaskBusy,
		model.ErrAlreadyPublished, model.ErrStateForbidden:
		status = http.StatusConflict
	}
	writeJSON(w, status, map[string]any{
		"code":    ae.Code,
		"message": ae.Message,
	})
}

// readJSON 解析请求体为 JSON，失败返回 400。
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeErr(w, model.Errorf(model.ErrInvalidInput, "请求体解析失败: %v", err))
		return false
	}
	return true
}

// pathID 解析路径中的数字 ID。
func pathID(r *http.Request) (int64, error) {
	return strToInt64(r.PathValue("id"))
}

func strToInt64(s string) (int64, error) {
	var n int64
	if s == "" {
		return 0, model.NewError(model.ErrInvalidInput, "缺少 ID")
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, model.Errorf(model.ErrInvalidInput, "非法 ID: %s", s)
		}
		n = n*10 + int64(c-'0')
	}
	return n, nil
}
