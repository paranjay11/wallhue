package api

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"wallhue/backend/internal/texture"
)

const maxTextureRequestBytes int64 = 50 << 20

func (s *Server) handleCreateTextures(w http.ResponseWriter, r *http.Request) {
	paths, cleanup, err := stageTexturePhotos(w, r, s.textures)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil {
		writeTextureError(w, err)
		return
	}
	batch, err := s.textures.Create(paths)
	if err != nil {
		writeTextureError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, batch)
}

func (s *Server) handleListTextures(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.textures.List())
}

func (s *Server) handleGetTexture(w http.ResponseWriter, r *http.Request) {
	item, err := s.textures.Get(r.PathValue("id"))
	if err != nil {
		writeTextureError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleTextureTile(w http.ResponseWriter, r *http.Request) {
	path, err := s.textures.TilePath(r.PathValue("id"))
	if err != nil {
		writeTextureError(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	http.ServeFile(w, r, path)
}

func (s *Server) handleDeleteTexture(w http.ResponseWriter, r *http.Request) {
	if err := s.textures.Delete(r.PathValue("id")); err != nil {
		writeTextureError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func stageTexturePhotos(w http.ResponseWriter, r *http.Request, textures *texture.Service) (paths []string, cleanup func(), err error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxTextureRequestBytes)
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, nil, fmt.Errorf("%w: expected multipart body", texture.ErrPhotoCount)
	}
	temporary, err := textures.NewStagingDirectory()
	if err != nil {
		return nil, nil, fmt.Errorf("create texture staging directory: %w", err)
	}
	cleanup = func() { _ = os.RemoveAll(temporary) }

	for {
		part, nextErr := reader.NextPart()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			var maxBytes *http.MaxBytesError
			if errors.As(nextErr, &maxBytes) {
				return nil, cleanup, nextErr
			}
			return nil, cleanup, fmt.Errorf("%w: malformed multipart body", texture.ErrPhotoCount)
		}
		if part.FormName() != "photos" || part.FileName() == "" {
			return nil, cleanup, fmt.Errorf("%w: use file field photos", texture.ErrPhotoCount)
		}
		if len(paths) >= 4 {
			return nil, cleanup, texture.ErrPhotoCount
		}
		file, createErr := os.CreateTemp(temporary, "photo-*")
		if createErr != nil {
			return nil, cleanup, fmt.Errorf("stage texture photo: %w", createErr)
		}
		written, copyErr := io.Copy(file, io.LimitReader(part, 12<<20+1))
		closeErr := file.Close()
		if copyErr != nil {
			return nil, cleanup, copyErr
		}
		if closeErr != nil {
			return nil, cleanup, fmt.Errorf("close staged texture photo: %w", closeErr)
		}
		if written > 12<<20 {
			return nil, cleanup, texture.ErrPhotoTooLarge
		}
		paths = append(paths, file.Name())
	}
	if len(paths) < 3 {
		return nil, cleanup, texture.ErrPhotoCount
	}
	return paths, cleanup, nil
}

func writeTextureError(w http.ResponseWriter, err error) {
	var quality *texture.QualityError
	var maxBytes *http.MaxBytesError
	switch {
	case errors.Is(err, texture.ErrPhotoCount):
		writeError(w, http.StatusBadRequest, "select exactly 3 or 4 photos in the photos field")
	case errors.Is(err, texture.ErrPhotoTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "a photo exceeds the 12 MiB limit")
	case errors.Is(err, texture.ErrUnsupportedFormat):
		writeError(w, http.StatusUnsupportedMediaType, "photos must be JPEG or PNG")
	case errors.Is(err, texture.ErrAnimatedImage):
		writeError(w, http.StatusUnsupportedMediaType, "animated images are not supported")
	case errors.Is(err, texture.ErrInvalidPhoto):
		writeError(w, http.StatusUnprocessableEntity, "a photo is unreadable or exceeds decoded limits")
	case errors.Is(err, texture.ErrQuality), errors.As(err, &quality):
		writeError(w, http.StatusUnprocessableEntity, "photos are too blurred or overexposed; retake them with even lighting")
	case errors.Is(err, texture.ErrNotFound):
		writeNotFound(w, "texture not found")
	case errors.As(err, &maxBytes):
		writeError(w, http.StatusRequestEntityTooLarge, "texture upload exceeds the 50 MiB limit")
	default:
		writeError(w, http.StatusInternalServerError, "texture processing failed")
	}
}
