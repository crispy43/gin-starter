package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"

	"example.com/gin-starter/internal/sr"
)

const maxBodyBytes = 1 << 20 // 1 MiB

type srHandler struct {
	service *sr.Service
}

type createSRRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (h srHandler) get(c *gin.Context) {
	item, ok := h.service.Get(c.Param("id"))
	if !ok {
		fail(c, http.StatusNotFound, "SR_NOT_FOUND", "SR을 찾을 수 없습니다.")
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h srHandler) create(c *gin.Context) {
	var input createSRRequest
	if !decodeJSON(c, &input) {
		return
	}

	item, err := h.service.Create(input.Title, input.Body)
	if errors.Is(err, sr.ErrInvalidRequest) {
		fail(c, http.StatusBadRequest, "INVALID_SR", sr.ErrInvalidRequest.Error())
		return
	}
	if err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "SR을 등록하지 못했습니다.")
		return
	}

	c.Header("Location", "/api/sr/"+item.ID)
	c.JSON(http.StatusCreated, item)
}

// decodeJSON accepts exactly one JSON value and reports client errors consistently.
func decodeJSON(c *gin.Context, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		fail(c, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "application/json 형식으로 요청해 주세요.")
		return false
	}

	reader := http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	defer reader.Close()
	dec := json.NewDecoder(reader)
	dec.DisallowUnknownFields()
	err = dec.Decode(dst)
	if err == nil {
		err = dec.Decode(new(any))
		if err == io.EOF {
			return true
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		fail(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "요청 본문은 1 MiB까지 허용됩니다.")
	} else {
		fail(c, http.StatusBadRequest, "INVALID_JSON", "JSON 형식과 필드 이름을 확인해 주세요.")
	}
	return false
}
