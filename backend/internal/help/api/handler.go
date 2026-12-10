package api

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"backend/internal/auth"
	"backend/internal/help"
	"backend/internal/shared/httpx"
)

const maxCheckFileSize = 10 << 20

var checkFileTypes = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"application/pdf": ".pdf",
}

var checkExtensionTypes = map[string]string{
	".jpg":  "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
	".pdf":  "application/pdf",
}

var (
	errCheckFileTooLarge = errors.New("check file is too large")
	errCheckFileType     = errors.New("only PDF, JPEG, PNG or WebP files are allowed")
)

type Handler struct {
	s         *help.Service
	checksDir string
}

func New(s *help.Service, filesDir string) *Handler {
	return &Handler{s: s, checksDir: filepath.Join(filesDir, "checks")}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/help", h.item)
	mux.HandleFunc("GET /api/help", h.list)
	mux.HandleFunc("GET /api/help/checks/{motherId}/{filename}", h.downloadCheck)
}

type itemRequest struct {
	MotherId int    `json:"mother_id"`
	Kind     string `json:"kind"`
	Sum      int    `json:"sum"`
	CheckUrl string `json:"check_url"`
}

type itemResponse struct {
	Id        int    `json:"id"`
	MotherId  int    `json:"mother_id"`
	Kind      string `json:"kind"`
	Sum       int    `json:"sum"`
	CheckUrl  string `json:"check_url"`
	CreatedAt string `json:"created_at"`
}

func handleToResponse(i *help.Item) itemResponse {
	return itemResponse{
		Id: i.Id, MotherId: i.MotherId, Kind: string(i.Kind),
		Sum: i.Sum, CheckUrl: i.CheckUrl, CreatedAt: i.CreatedAt.Format(httpx.APITime),
	}
}

func (h *Handler) item(w http.ResponseWriter, r *http.Request) {
	var req itemRequest
	var checkPath string
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, maxCheckFileSize+(1<<20))
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			if httpx.IsMaxBytesExceeded(err) {
				httpx.WriteError(w, http.StatusRequestEntityTooLarge, "check file must be 10 MB or smaller")
				return
			}
			httpx.WriteError(w, http.StatusBadRequest, "incorrect form data")
			return
		}
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}
		motherID, motherErr := strconv.Atoi(r.FormValue("mother_id"))
		sum, sumErr := strconv.Atoi(r.FormValue("sum"))
		if motherErr != nil || sumErr != nil {
			httpx.WriteError(w, http.StatusUnprocessableEntity, "incorrect help details")
			return
		}
		req.MotherId = motherID
		req.Kind = r.FormValue("kind")
		req.Sum = sum
		req.CheckUrl = strings.TrimSpace(r.FormValue("check_url"))

		file, _, err := r.FormFile("file")
		if err == nil {
			defer file.Close()
			req.CheckUrl, checkPath, err = h.storeCheckFile(file, req.MotherId)
			if err != nil {
				switch {
				case errors.Is(err, errCheckFileTooLarge):
					httpx.WriteError(w, http.StatusRequestEntityTooLarge, "check file must be 10 MB or smaller")
				case errors.Is(err, errCheckFileType):
					httpx.WriteError(w, http.StatusUnprocessableEntity, err.Error())
				default:
					httpx.WriteError(w, http.StatusInternalServerError, "could not save check file")
				}
				return
			}
		} else if !errors.Is(err, http.ErrMissingFile) {
			if httpx.IsMaxBytesExceeded(err) {
				httpx.WriteError(w, http.StatusRequestEntityTooLarge, "check file must be 10 MB or smaller")
			} else {
				httpx.WriteError(w, http.StatusBadRequest, "incorrect check file")
			}
			return
		}
	} else {
		var err error
		req, err = httpx.ReadJSON[itemRequest](w, r)
		if err != nil {
			if httpx.IsMaxBytesExceeded(err) {
				httpx.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
				return
			}
			httpx.WriteError(w, http.StatusBadRequest, "incorrect JSON")
			return
		}
	}

	item, err := h.s.Item(r.Context(), req.MotherId, help.Kind(req.Kind), req.Sum, req.CheckUrl)
	if err != nil {
		if checkPath != "" {
			_ = os.Remove(checkPath)
		}
		h.writeDomainError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, handleToResponse(item))
}

func (h *Handler) storeCheckFile(file io.Reader, motherID int) (string, string, error) {
	data, err := io.ReadAll(io.LimitReader(file, maxCheckFileSize+1))
	if err != nil {
		return "", "", err
	}
	if len(data) > maxCheckFileSize {
		return "", "", errCheckFileTooLarge
	}
	contentType := http.DetectContentType(data[:min(len(data), 512)])
	extension, ok := checkFileTypes[contentType]
	if !ok {
		return "", "", errCheckFileType
	}
	fileDir := filepath.Join(h.checksDir, strconv.Itoa(motherID))
	if err := os.MkdirAll(fileDir, 0o750); err != nil {
		return "", "", err
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", err
	}
	filename := hex.EncodeToString(randomBytes) + extension
	filePath := filepath.Join(fileDir, filename)
	if err := os.WriteFile(filePath, data, 0o600); err != nil {
		return "", "", err
	}
	return "/api/help/checks/" + strconv.Itoa(motherID) + "/" + filename, filePath, nil
}

func (h *Handler) downloadCheck(w http.ResponseWriter, r *http.Request) {
	motherID, err := httpx.PathID(r, "motherId")
	if err != nil || motherID <= 0 {
		http.NotFound(w, r)
		return
	}
	if !auth.RequireOwnershipOrAdmin(w, r, motherID) {
		return
	}
	filename := r.PathValue("filename")
	if !validCheckFilename(filename) {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(filepath.Join(h.checksDir, strconv.Itoa(motherID), filename))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()

	contentType := checkExtensionTypes[filepath.Ext(filename)]
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	if _, err := io.Copy(w, file); err != nil {
		return
	}
}

func validCheckFilename(filename string) bool {
	if filepath.Base(filename) != filename {
		return false
	}
	extension := filepath.Ext(filename)
	if _, ok := checkExtensionTypes[extension]; !ok {
		return false
	}
	name := strings.TrimSuffix(filename, extension)
	if len(name) != 32 {
		return false
	}
	_, err := hex.DecodeString(name)
	return err == nil
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.s.List(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal database error")
		return
	}

	result := make([]itemResponse, 0, len(items))
	for _, i := range items {
		result = append(result, handleToResponse(i))
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) writeDomainError(w http.ResponseWriter, err error) {
	if errors.Is(err, help.ErrorCheck) || errors.Is(err, help.ErrorSum) ||
		errors.Is(err, help.ErrorMum) || errors.Is(err, help.ErrorKind) {

		httpx.WriteError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	httpx.WriteError(w, http.StatusInternalServerError, "something went wrong")
}
