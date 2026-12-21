package api

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/zachcurry13/recipebank/internal/store"
)

// handleConnectPhotos (key, no cookie) takes 1 to 4 photos of one recipe, as multipart files
// named "photo" or JSON {"photos": ["data:image/jpeg;base64,…"], "area": "kitchen"}.
func (s *Server) handleConnectPhotos(w http.ResponseWriter, r *http.Request) {
	u, ok := s.connectUser(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 40<<20)
	datas, area, err := connectPhotos(r)
	if err != nil {
		connectErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(datas) == 0 || len(datas) > 4 {
		connectErr(w, http.StatusBadRequest, "send 1 to 4 photos of one recipe")
		return
	}
	var names []string
	for _, d := range datas {
		name, err := s.savePhoto(d)
		if err != nil {
			connectErr(w, http.StatusBadRequest, err.Error())
			return
		}
		names = append(names, name)
	}
	id, err := s.queueLater(u, store.Later{Kind: "photo", Photos: names}, area)
	connectAnswer(w, id, "", err)
}

// connectPhotos reads the photos out of either kind of request.
func connectPhotos(r *http.Request) (datas [][]byte, area string, err error) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err = r.ParseMultipartForm(8 << 20); err != nil {
			return nil, "", err
		}
		defer r.MultipartForm.RemoveAll() // Go only clears big uploads' temp files on the request it started with, not on a router's copy
		for _, h := range r.MultipartForm.File["photo"] {
			f, err := h.Open()
			if err != nil {
				return nil, "", err
			}
			b, err := io.ReadAll(io.LimitReader(f, maxPhoto+1))
			f.Close()
			if err != nil {
				return nil, "", err
			}
			datas = append(datas, b)
		}
		return datas, r.FormValue("area"), nil
	}
	var body struct {
		Photos []string `json:"photos"`
		Area   string   `json:"area"`
	}
	if err = json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, "", err
	}
	for _, p := range body.Photos {
		_, b64, _ := strings.Cut(p, ",")
		if b64 == "" {
			b64 = p // plain base64 is fine too
		}
		b, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return nil, "", err
		}
		datas = append(datas, b)
	}
	return datas, body.Area, nil
}
