package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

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

// uploadsOnly serves nothing but the adding of photos, over connections in memory, so that a test can run it
// on made-up time.
type uploadsOnly struct {
	t     *testing.T
	app   *App
	album library.Album
	// storing is how long the card takes to say how much room it has, which comes before the photo is unpacked.
	storing time.Duration
}

func serveUploads(t *testing.T) *uploadsOnly {
	t.Helper()
	served := &uploadsOnly{t: t}
	// The server takes half a second to be done with a connection it has closed
	t.Cleanup(func() { time.Sleep(time.Second) })
	photos := library.Open(t.TempDir(), func() (uint64, error) {
		time.Sleep(served.storing)
		return 10_000_000_000, nil
	})
	served.app = &App{
		config:  Config{Log: log.New(io.Discard, "", 0)},
		library: photos,
		uploads: make(chan struct{}, simultaneousUploads),
	}
	var err error
	if served.album, err = photos.CreateAlbum("Tides"); err != nil {
		t.Fatal(err)
	}
	return served
}

// phone connects and sends the start of an upload of so many bytes.
func (served *uploadsOnly) phone(size int, sent []byte) net.Conn {
	served.t.Helper()
	phone, end := net.Pipe()
	served.t.Cleanup(func() { phone.Close() })

	mux := http.NewServeMux()
	mux.Handle("POST /api/albums/{album}/photos", inTurn(served.app.uploads, busySentence, served.app.addPhoto))
	// The limits of the app's own server
	server := &http.Server{Handler: mux, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second}
	listener := &oneConnection{connection: end, closed: make(chan struct{})}
	go server.Serve(listener)
	served.t.Cleanup(func() { server.Close() })

	fmt.Fprintf(phone, "POST /api/albums/%s/photos HTTP/1.1\r\nHost: display\r\nContent-Length: %d\r\n\r\n",
		served.album.ID, size)
	phone.Write(sent)
	return phone
}

func (served *uploadsOnly) answerTo(phone net.Conn) (code int, body string) {
	served.t.Helper()
	response, err := http.ReadResponse(bufio.NewReader(phone), nil)
	if err != nil {
		served.t.Fatal(err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		served.t.Fatal(err)
	}
	return response.StatusCode, string(content)
}

// oneConnection is a listener that accepts one connection.
type oneConnection struct {
	connection net.Conn
	closed     chan struct{}
}

func (listener *oneConnection) Accept() (net.Conn, error) {
	if connection := listener.connection; connection != nil {
		listener.connection = nil
		return connection, nil
	}
	<-listener.closed
	return nil, net.ErrClosed
}

func (listener *oneConnection) Close() error {
	close(listener.closed)
	return nil
}

func (listener *oneConnection) Addr() net.Addr { return &net.TCPAddr{} }

func TestPhonesThatStopHalfWayMakeRoomForTheOthers(t *testing.T) {
	photo := pngOf(t, 80, 60, color.White)
	synctest.Test(t, func(t *testing.T) {
		served := serveUploads(t)
		started := time.Now()
		var stalled []net.Conn
		for range simultaneousUploads {
			stalled = append(stalled, served.phone(len(photo), photo[:10]))
		}
		synctest.Wait()

		// The next is not kept waiting, because it holds one of the few connections of the whole dashboard
		code, body := served.answerTo(served.phone(len(photo), nil))
		if code != http.StatusServiceUnavailable || !strings.Contains(body, busySentence) {
			t.Errorf("with every place taken an upload answered %d %s", code, body)
		}
		if took := time.Since(started); took > 10*time.Second {
			t.Errorf("an upload waited %v for a place", took)
		}

		for _, phone := range stalled {
			if code, body := served.answerTo(phone); code != http.StatusRequestTimeout {
				t.Errorf("a phone that stopped half way was answered %d %s", code, body)
			}
		}
		if took := time.Since(started); took > uploadLimit+time.Second {
			t.Errorf("phones that stopped half way kept their places for %v", took)
		}
		if code, body := served.answerTo(served.phone(len(photo), photo)); code != http.StatusCreated {
			t.Errorf("the next photo was answered %d %s", code, body)
		}
	})
}

func TestAPhotoThatArrivesAtTheLastMomentIsStillStored(t *testing.T) {
	photo := pngOf(t, 80, 60, color.White)
	synctest.Test(t, func(t *testing.T) {
		served := serveUploads(t)
		served.storing = 5 * time.Second
		phone := served.phone(len(photo), photo[:10])
		time.Sleep(uploadLimit - time.Second)
		phone.Write(photo[10:])
		if code, body := served.answerTo(phone); code != http.StatusCreated {
			t.Errorf("answered %d %s", code, body)
		}
	})
}

func TestThePhotoOfAPhoneThatLeftIsNotUnpacked(t *testing.T) {
	photo := pngOf(t, 80, 60, color.White)
	synctest.Test(t, func(t *testing.T) {
		served := serveUploads(t)
		served.storing = 5 * time.Second
		phone := served.phone(len(photo), photo)
		time.Sleep(time.Second)
		phone.Close()
		time.Sleep(served.storing)
		synctest.Wait()
		if got := served.app.library.Usage().PhotoCount; got != 0 {
			t.Errorf("%d photos were added", got)
		}
		if len(served.app.uploads) != 0 {
			t.Error("the place was not given back")
		}
	})
}

func TestAPhotoCutOffByTheEndOfTheAppIsToBeSentAgain(t *testing.T) {
	r := startApp(t, false, nil)
	album := decode[library.Album](t, r.jsonFrom(http.MethodPost, "/api/albums", `{"name":"Tides"}`, nil),
		http.StatusCreated)
	request := changing(t, http.MethodPost, "/api/albums/"+album.ID+"/photos", string(pngOf(t, 9, 9, color.White)))
	request.Header.Set("Content-Type", "image/png")
	ctx, stop := context.WithCancel(request.Context())
	stop()
	// Not 400, which the dashboard takes for a photo that can never be added
	r.want(r.ask(request.WithContext(ctx)), http.StatusServiceUnavailable, `{"error":"`+busySentence+`"}`)
}
