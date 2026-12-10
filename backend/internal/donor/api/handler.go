package api

import (
	"net/http"

	"backend/internal/donor"
	"backend/internal/shared/httpx"
)

type Handler struct {
	s      *donor.Service
	mapper *httpx.ErrorMapper
}

func New(s *donor.Service) *Handler {
	return &Handler{
		s: s,
		mapper: httpx.NewErrorMapper(
			httpx.WithNotFound(donor.ErrorNotFound),
			httpx.WithValidation(
				donor.ErrorName, donor.ErrorKind,
				donor.ErrorEmail, donor.ErrorAmount, donor.ErrorDonationType,
				donor.ErrorItemDescription, donor.ErrorQuantity,
				donor.ErrorDate,
			),
		),
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/donors", h.create)
	mux.HandleFunc("GET /api/donors", h.list)
	mux.HandleFunc("GET /api/donors/{id}", h.get)
	mux.HandleFunc("PUT /api/donors/{id}", h.update)
	mux.HandleFunc("POST /api/donors/{id}/donations", h.addDonation)
}

type donorBody struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Comment string `json:"comment"`
}

type donorResponse struct {
	Id        int    `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	Comment   string `json:"comment"`
	CreatedAt string `json:"created_at"`
}

type summaryResponse struct {
	donorResponse
	Total         int `json:"total"`
	Count         int `json:"count"`
	GoodsQuantity int `json:"goods_quantity"`
}

type donationResponse struct {
	Id              int    `json:"id"`
	DonorId         int    `json:"donor_id"`
	Type            string `json:"type"`
	Amount          int    `json:"amount"`
	ItemDescription string `json:"item_description"`
	Quantity        int    `json:"quantity"`
	Date            string `json:"date"`
	Comment         string `json:"comment"`
}

type donorGetResponse struct {
	Donor     donorResponse      `json:"donor"`
	Donations []donationResponse `json:"donations"`
}

func toDonor(d *donor.Donor) donorResponse {
	return donorResponse{
		Id: d.Id, Name: d.Name, Kind: d.Kind, Phone: d.Phone, Email: d.Email,
		Comment: d.Comment, CreatedAt: d.CreatedAt.Format(httpx.APITime),
	}
}

func toDonation(n *donor.Donation) donationResponse {
	return donationResponse{Id: n.Id, DonorId: n.DonorId, Type: n.Type, Amount: n.Amount, ItemDescription: n.ItemDescription, Quantity: n.Quantity, Date: n.Date, Comment: n.Comment}
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	req, err := httpx.ReadJSON[donorBody](w, r)
	if err != nil {
		if httpx.IsMaxBytesExceeded(err) {
			httpx.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, "incorrect JSON")
		return
	}
	d, err := h.s.Create(req.Name, req.Kind, req.Phone, req.Email, req.Comment)
	if err != nil {
		h.mapper.Handle(w, "create donor", err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toDonor(d))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.s.List(r.URL.Query().Get("q"))
	if err != nil {
		h.mapper.Handle(w, "list donors", err)
		return
	}
	result := []summaryResponse{}
	for _, s := range items {
		result = append(result, summaryResponse{
			donorResponse: toDonor(&s.Donor), Total: s.Total, Count: s.Count, GoodsQuantity: s.GoodsQuantity,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "incorrect id")
		return
	}
	d, donations, err := h.s.Get(id)
	if err != nil {
		h.mapper.Handle(w, "get donor", err)
		return
	}
	list := []donationResponse{}
	for _, n := range donations {
		list = append(list, toDonation(n))
	}
	httpx.WriteJSON(w, http.StatusOK, donorGetResponse{Donor: toDonor(d), Donations: list})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "incorrect id")
		return
	}
	req, err := httpx.ReadJSON[donorBody](w, r)
	if err != nil {
		if httpx.IsMaxBytesExceeded(err) {
			httpx.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, "incorrect JSON")
		return
	}
	d, err := h.s.Update(id, req.Name, req.Kind, req.Phone, req.Email, req.Comment)
	if err != nil {
		h.mapper.Handle(w, "update donor", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toDonor(d))
}

func (h *Handler) addDonation(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "incorrect id")
		return
	}
	req, err := httpx.ReadJSON[struct {
		Type            string `json:"type"`
		Amount          int    `json:"amount"`
		ItemDescription string `json:"item_description"`
		Quantity        int    `json:"quantity"`
		Date            string `json:"date"`
		Comment         string `json:"comment"`
	}](w, r)
	if err != nil {
		if httpx.IsMaxBytesExceeded(err) {
			httpx.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, "incorrect JSON")
		return
	}
	n, err := h.s.AddDonation(id, req.Type, req.Amount, req.ItemDescription, req.Quantity, req.Date, req.Comment)
	if err != nil {
		h.mapper.Handle(w, "add donation", err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toDonation(n))
}
