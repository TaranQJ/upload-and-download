package web

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/internal/adapters/fs/files"
	"github.com/gtsteffaniak/filebrowser/backend/internal/appicon"
	"github.com/gtsteffaniak/filebrowser/backend/internal/utils"
)

// appIconHandler serves the extracted application icon (APK/EXE) for authenticated users.
func appIconHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	path := r.URL.Query().Get("path")
	source := r.URL.Query().Get("source")
	if path == "" || source == "" {
		return http.StatusBadRequest, fmt.Errorf("invalid request path")
	}
	filePerms, err := effectiveFilePerms(d, source)
	if err != nil {
		return http.StatusForbidden, err
	}
	if !filePerms.View {
		return http.StatusForbidden, fmt.Errorf("user is not allowed to view files in this source")
	}
	fileInfo, err := files.FileInfoFaster(utils.FileOptions{
		Path:           path,
		Source:         source,
		Expand:         false,
		FollowSymlinks: true,
	}, d.User)
	if err != nil {
		return ErrToStatus(err), err
	}
	if fileInfo.Type == "directory" {
		return http.StatusNotFound, fmt.Errorf("app icon not available")
	}
	return serveAppIcon(w, r, fileInfo.RealPath, fileInfo.Name, fileInfo.ModTime, fileInfo.Size, false)
}

// publicAppIconHandler serves the extracted application icon for public shares.
func publicAppIconHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	if d.Share.ShareType == "upload" || d.Share.DisableThumbnails {
		return http.StatusNotFound, fmt.Errorf("app icon not available")
	}
	if d.FileInfo.Type == "directory" {
		return http.StatusNotFound, fmt.Errorf("app icon not available")
	}
	return serveAppIcon(w, r, d.FileInfo.RealPath, d.FileInfo.Name, d.FileInfo.ModTime, d.FileInfo.Size, true)
}

func serveAppIcon(w http.ResponseWriter, r *http.Request, realPath, name string, modTime time.Time, size int64, public bool) (int, error) {
	if !appicon.Supported(name) {
		return http.StatusNotFound, fmt.Errorf("app icon not available")
	}
	data, err := appicon.ExtractCached(realPath, name, modTime, size)
	if err != nil {
		return http.StatusNotFound, err
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if public {
		w.Header().Set("Cache-Control", "public, max-age=86400")
	} else {
		w.Header().Set("Cache-Control", "private, max-age=86400")
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	if r.Method == http.MethodHead {
		return http.StatusOK, nil
	}
	if _, err := w.Write(data); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
