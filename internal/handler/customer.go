package handler

import (
	"net/http"

	"github.com/mayandev1/aryan-api/internal/model"
	"github.com/mayandev1/aryan-api/internal/service"
)

// CustomerHandler expõe as operações de clientes via HTTP.
type CustomerHandler struct {
	svc *service.CustomerService
}

func NewCustomerHandler(svc *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{svc: svc}
}

// CustomerListResponse é a resposta paginada da listagem de clientes.
type CustomerListResponse struct {
	Data   []model.Customer `json:"data"`
	Limit  int              `json:"limit" example:"20"`
	Offset int              `json:"offset" example:"0"`
}

// Create cadastra um cliente.
//
//	@Summary		Create a customer
//	@Description	Roles: ADMIN, SALES.
//	@Description	Email is stored in lowercase and must be unique (case-insensitive).
//	@Tags			customers
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		model.CustomerInput	true	"Customer data"
//	@Success		201		{object}	model.Customer
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		403		{object}	ErrorResponse
//	@Failure		409		{object}	ErrorResponse	"Email already registered"
//	@Failure		422		{object}	ErrorResponse
//	@Router			/customers [post]
func (h *CustomerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in model.CustomerInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}

	customer, err := h.svc.Create(r.Context(), in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Location", "/customers/"+customer.ID)
	writeJSON(w, http.StatusCreated, customer)
}

// List lista clientes com paginação.
//
//	@Summary	List customers
//	@Description	Roles: ADMIN, SALES, LOGISTICS, FINANCE.
//	@Tags		customers
//	@Produce	json
//	@Security	BearerAuth
//	@Param		limit	query		int	false	"Page size (1-100)"	default(20)
//	@Param		offset	query		int	false	"Items to skip"		default(0)
//	@Success	200		{object}	CustomerListResponse
//	@Failure	400		{object}	ErrorResponse
//	@Failure	401		{object}	ErrorResponse
//	@Router		/customers [get]
func (h *CustomerHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := pagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}

	customers, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, CustomerListResponse{Data: customers, Limit: limit, Offset: offset})
}

// Get busca um cliente pelo ID.
//
//	@Summary	Get a customer
//	@Description	Roles: ADMIN, SALES, LOGISTICS, FINANCE.
//	@Tags		customers
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"Customer ID (UUID)"
//	@Success	200	{object}	model.Customer
//	@Failure	400	{object}	ErrorResponse
//	@Failure	401	{object}	ErrorResponse
//	@Failure	404	{object}	ErrorResponse
//	@Router		/customers/{id} [get]
func (h *CustomerHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}

	customer, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, customer)
}

// Update substitui os dados de um cliente.
//
//	@Summary	Update a customer
//	@Description	Roles: ADMIN, SALES.
//	@Tags		customers
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string				true	"Customer ID (UUID)"
//	@Param		body	body		model.CustomerInput	true	"Customer data"
//	@Success	200		{object}	model.Customer
//	@Failure	400		{object}	ErrorResponse
//	@Failure	401		{object}	ErrorResponse
//	@Failure	403		{object}	ErrorResponse
//	@Failure	404		{object}	ErrorResponse
//	@Failure	409		{object}	ErrorResponse	"Email already registered"
//	@Failure	422		{object}	ErrorResponse
//	@Router		/customers/{id} [put]
func (h *CustomerHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}

	var in model.CustomerInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}

	customer, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, customer)
}

// Delete exclui um cliente sem pedidos.
//
//	@Summary		Delete a customer
//	@Description	Roles: ADMIN, SALES.
//	@Description	Customers with orders cannot be deleted (409).
//	@Tags			customers
//	@Security		BearerAuth
//	@Param			id	path	string	true	"Customer ID (UUID)"
//	@Success		204
//	@Failure		400	{object}	ErrorResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		403	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		409	{object}	ErrorResponse	"Customer has orders"
//	@Router			/customers/{id} [delete]
func (h *CustomerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
