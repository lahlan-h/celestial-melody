package app

import (
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/library"
)

const (
	// A phone at the edge of the Wi-Fi needs a while for a photo
	uploadLimit = 60 * time.Second
	// A photo never changes under its id
	photoCaching = "private, max-age=31536000, immutable"
)

var libraryRefusals = []struct {
	err  error
	code int
}{
	{library.ErrAlbumNotFound, http.StatusNotFound},
	{library.ErrPhotoNotFound, http.StatusNotFound},
	{library.ErrName, http.StatusBadRequest},
	{library.ErrNotAPhoto, http.StatusBadRequest},
	{library.ErrDamagedPhoto, http.StatusBadRequest},
	{library.ErrTooManyPixels, http.StatusBadRequest},
	{library.ErrTooManyAlbums, http.StatusConflict},
	{library.ErrAlbumFull, http.StatusConflict},
	{library.ErrOrder, http.StatusConflict},
	{library.ErrTooManyBytes, http.StatusRequestEntityTooLarge},
	{library.ErrStorageFull, http.StatusInsufficientStorage},
	{library.ErrCannotSave, http.StatusInsufficientStorage},
}

// refuse answers with the library's sentence for the owner and logs the technical cause behind it.
func (a *App) refuse(response http.ResponseWriter, err error) {
	for _, known := range libraryRefusals {
		if errors.Is(err, known.err) {
			if err != known.err {
				a.config.Log.Printf("library: %v", err)
			}
			writeError(response, known.code, known.err.Error())
			return
		}
	}
	a.config.Log.Printf("library: %v", err)
	writeError(response, http.StatusInternalServerError, "The display couldn't read this from its storage.")
}

// answer writes what the library returned, or its refusal.
func (a *App) answer(response http.ResponseWriter, code int, body any, err error) {
	if err != nil {
		a.refuse(response, err)
		return
	}
	writeJSON(response, code, body)
}

func (a *App) serveAlbums(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, a.library.Albums())
}

func (a *App) createAlbum(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		Name string `json:"name"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	album, err := a.library.CreateAlbum(wanted.Name)
	a.answer(response, http.StatusCreated, album, err)
}

func (a *App) serveAlbum(response http.ResponseWriter, request *http.Request) {
	album, err := a.library.Album(request.PathValue("album"))
	a.answer(response, http.StatusOK, album, err)
}

func (a *App) changeAlbum(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		Name       *string `json:"name"`
		InRotation *bool   `json:"in_rotation"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	album, err := a.library.UpdateAlbum(request.PathValue("album"), library.AlbumChange(wanted))
	a.answer(response, http.StatusOK, album, err)
}

func (a *App) deleteAlbum(response http.ResponseWriter, request *http.Request) {
	a.answerDeleted(response, a.library.DeleteAlbum(request.PathValue("album")))
}

func (a *App) removePhoto(response http.ResponseWriter, request *http.Request) {
	a.answerDeleted(response, a.library.RemovePhoto(request.PathValue("album"), request.PathValue("photo")))
}

func (a *App) answerDeleted(response http.ResponseWriter, err error) {
	if err != nil {
		a.refuse(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}

func (a *App) reorderAlbum(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		PhotoIDs []string `json:"photo_ids"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	album, err := a.library.ReorderPhotos(request.PathValue("album"), wanted.PhotoIDs)
	a.answer(response, http.StatusOK, album, err)
}

func (a *App) addPhoto(response http.ResponseWriter, request *http.Request) {
	// The device has no memory for a whole household's uploads at once, so the others wait before they are read
	select {
	case a.uploads <- struct{}{}:
		defer func() { <-a.uploads }()
	case <-request.Context().Done():
		return
	}
	// The server's own limits are for requests of a few kilobytes
	controller := http.NewResponseController(response)
	controller.SetReadDeadline(time.Now().Add(uploadLimit))
	controller.SetWriteDeadline(time.Now().Add(2 * uploadLimit))

	content, err := io.ReadAll(http.MaxBytesReader(response, request.Body, library.MaximumUploadBytes))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		a.refuse(response, library.ErrTooManyBytes)
		return
	case err != nil:
		writeError(response, http.StatusBadRequest, "The photo was cut short on its way. Try again.")
		return
	}
	photo, err := a.library.AddPhoto(request.PathValue("album"), content)
	a.answer(response, http.StatusCreated, photo, err)
}

// servePhoto serves one of a photo's pictures.
func (a *App) servePhoto(open func(photoID string) (*os.File, error)) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		file, err := open(request.PathValue("photo"))
		if err != nil {
			a.refuse(response, err)
			return
		}
		defer file.Close()
		response.Header().Set("Content-Type", "image/jpeg")
		response.Header().Set("Cache-Control", photoCaching)
		http.ServeContent(response, request, "", time.Time{}, file)
	}
}
