package app

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/library"
)

func pngOf(t *testing.T, width, height int, c color.Color) []byte {
	t.Helper()
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.Set(x, y, c)
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func (r *running) upload(albumID, contentType string, content []byte) *httptest.ResponseRecorder {
	r.t.Helper()
	request := changing(r.t, http.MethodPost, "/api/albums/"+albumID+"/photos", string(content))
	request.Header.Set("Content-Type", contentType)
	return r.ask(request)
}

func decode[T any](t *testing.T, answer *httptest.ResponseRecorder, wantCode int) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(answer.Body.Bytes(), &value); err != nil || answer.Code != wantCode {
		t.Fatalf("answered %d %s (%v), want %d", answer.Code, answer.Body, err, wantCode)
	}
	return value
}

func TestAnAlbumIsMadeFilledOrderedAndRemoved(t *testing.T) {
	r := startApp(t, false, nil)
	r.want(r.jsonFrom(http.MethodGet, "/api/albums", "", nil), http.StatusOK, "[]")

	album := decode[library.Album](t, r.jsonFrom(http.MethodPost, "/api/albums", `{"name":"Tides"}`, nil),
		http.StatusCreated)
	path := "/api/albums/" + album.ID
	red := decode[library.Photo](t, r.upload(album.ID, "image/png", pngOf(t, 80, 60, color.NRGBA{R: 255, A: 255})),
		http.StatusCreated)
	var asJPEG bytes.Buffer
	if err := jpeg.Encode(&asJPEG, image.NewGray(image.Rect(0, 0, 70, 90)), nil); err != nil {
		t.Fatal(err)
	}
	grey := decode[library.Photo](t, r.upload(album.ID, "image/jpeg", asJPEG.Bytes()), http.StatusCreated)

	r.jsonFrom(http.MethodPut, path+"/order", `{"photo_ids":["`+grey.ID+`","`+red.ID+`"]}`, nil)
	r.jsonFrom(http.MethodPatch, path, `{"name":"High tides"}`, nil)
	full := decode[library.AlbumWithPhotos](t, r.jsonFrom(http.MethodGet, path, "", nil), http.StatusOK)
	if full.Name != "High tides" || len(full.Photos) != 2 || full.Photos[0].ID != grey.ID || !full.InRotation {
		t.Errorf("the album is %+v", full)
	}

	for _, kind := range []string{"image", "thumb"} {
		answer := r.ask(httptest.NewRequest(http.MethodGet, "/api/photos/"+red.ID+"/"+kind, nil))
		if _, err := jpeg.Decode(answer.Body); err != nil || answer.Header().Get("Content-Type") != "image/jpeg" ||
			answer.Header().Get("Cache-Control") != photoCaching {
			t.Errorf("the %s answered %d %v (%v)", kind, answer.Code, answer.Header(), err)
		}
	}

	r.want(r.jsonFrom(http.MethodDelete, path+"/photos/"+red.ID, "", nil), http.StatusNoContent, "")
	r.want(r.jsonFrom(http.MethodDelete, path, "", nil), http.StatusNoContent, "")
	r.want(r.jsonFrom(http.MethodGet, path, "", nil), http.StatusNotFound,
		`{"error":"`+library.ErrAlbumNotFound.Error()+`"}`)
}

func TestWhatTheLibraryRefusesComesBackAsItsSentence(t *testing.T) {
	r := startApp(t, false, nil)
	album := decode[library.Album](t, r.jsonFrom(http.MethodPost, "/api/albums", `{"name":"Tides"}`, nil),
		http.StatusCreated)
	refusal := func(err error) string { return `{"error":"` + err.Error() + `"}` }

	r.want(r.jsonFrom(http.MethodPost, "/api/albums", `{"name":"  "}`, nil), http.StatusBadRequest,
		refusal(library.ErrName))
	r.want(r.jsonFrom(http.MethodPatch, "/api/albums/..%2F..%2Fsettings", `{"name":"x"}`, nil), http.StatusNotFound,
		refusal(library.ErrAlbumNotFound))
	r.want(r.jsonFrom(http.MethodPut, "/api/albums/"+album.ID+"/order", `{"photo_ids":["nope"]}`, nil),
		http.StatusConflict, refusal(library.ErrOrder))
	r.want(r.jsonFrom(http.MethodGet, "/api/photos/..%2Findex.json/image", "", nil), http.StatusNotFound,
		refusal(library.ErrPhotoNotFound))
	r.want(r.jsonFrom(http.MethodDelete, "/api/albums/"+album.ID+"/photos/nope", "", nil), http.StatusNotFound,
		refusal(library.ErrPhotoNotFound))

	r.want(r.upload(album.ID, "image/png", []byte("not a picture")), http.StatusBadRequest,
		refusal(library.ErrNotAPhoto))
	r.want(r.upload("nope", "image/png", pngOf(t, 9, 9, color.White)), http.StatusNotFound,
		refusal(library.ErrAlbumNotFound))
	r.want(r.upload(album.ID, "image/png", make([]byte, library.MaximumUploadBytes+1)),
		http.StatusRequestEntityTooLarge, refusal(library.ErrTooManyBytes))
	if answer := r.upload(album.ID, "text/html", []byte("<script>")); answer.Code != http.StatusForbidden {
		t.Errorf("an upload of HTML answered %d", answer.Code)
	}
	oversized := `{"name":"` + strings.Repeat("n", maxRequestBody) + `"}`
	if answer := r.jsonFrom(http.MethodPost, "/api/albums", oversized, nil); answer.Code !=
		http.StatusRequestEntityTooLarge {
		t.Errorf("an oversized request answered %d", answer.Code)
	}
}
