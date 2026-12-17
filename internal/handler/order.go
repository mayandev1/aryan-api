package handler

import (
	"net/http"

	"github.com/mayandev1/aryan-api/internal/middleware"
	"github.com/mayandev1/aryan-api/internal/model"
	"github.com/mayandev1/aryan-api/internal/service"
)

// OrderHandler expõe as operações de pedidos via HTTP.
type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// OrderListResponse é a resposta paginada da listagem de pedidos.
type OrderListResponse struct {
	Data   []model.Order `json:"data"`
	Limit  int           `json:"limit" example:"20"`
	Offset int           `json:"offset" example:"0"`
}

// Create cria um pedido com status PENDING.
//
//	@Summary		Create an order
//	@Description	Roles: ADMIN, SALES.
//	@Description	New orders start as PENDING. total_amount: non-negative, up to 2 decimal places.
//	@Tags			orders
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		model.CreateOrderInput	true	"Order data"
//	@Success		201		{object}	model.Order
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		403		{object}	ErrorResponse
//	@Failure		422		{object}	ErrorResponse	"Validation error or customer not found"
//	@Router			/orders [post]
func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in model.CreateOrderInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}

	order, err := h.svc.Create(r.Context(), in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Location", "/orders/"+order.ID)
	writeJSON(w, http.StatusCreated, order)
}

// List lista pedidos com paginação.
//
//	@Summary	List orders
//	@Description	Roles: ADMIN, SALES, LOGISTICS, FINANCE.
//	@Tags		orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		limit	query		int	false	"Page size (1-100)"	default(20)
//	@Param		offset	query		int	false	"Items to skip"		default(0)
//	@Success	200		{object}	OrderListResponse
//	@Failure	400		{object}	ErrorResponse
//	@Failure	401		{object}	ErrorResponse
//	@Router		/orders [get]
func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := pagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}

	orders, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, OrderListResponse{Data: orders, Limit: limit, Offset: offset})
}

// ListByCustomer lista os pedidos de um cliente.
//
//	@Summary	List orders of a customer
//	@Description	Roles: ADMIN, SALES, LOGISTICS, FINANCE.
//	@Tags		orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string	true	"Customer ID (UUID)"
//	@Param		limit	query		int		false	"Page size (1-100)"	default(20)
//	@Param		offset	query		int		false	"Items to skip"		default(0)
//	@Success	200		{object}	OrderListResponse
//	@Failure	400		{object}	ErrorResponse
//	@Failure	401		{object}	ErrorResponse
//	@Failure	404		{object}	ErrorResponse	"Customer not found"
//	@Router		/customers/{id}/orders [get]
func (h *OrderHandler) ListByCustomer(w http.ResponseWriter, r *http.Request) {
	customerID, err := pathID(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}
	limit, offset, err := pagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}

	orders, err := h.svc.ListByCustomer(r.Context(), customerID, limit, offset)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, OrderListResponse{Data: orders, Limit: limit, Offset: offset})
}

// Get busca um pedido pelo ID.
//
//	@Summary	Get an order
//	@Description	Roles: ADMIN, SALES, LOGISTICS, FINANCE.
//	@Tags		orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"Order ID (UUID)"
//	@Success	200	{object}	model.Order
//	@Failure	400	{object}	ErrorResponse
//	@Failure	401	{object}	ErrorResponse
//	@Failure	404	{object}	ErrorResponse
//	@Router		/orders/{id} [get]
func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}

	order, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

// Update altera descrição e valor de um pedido PENDING.
//
//	@Summary		Update an order
//	@Description	Roles: ADMIN, SALES.
//	@Description	Only PENDING orders can be edited (409 otherwise).
//	@Tags			orders
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"Order ID (UUID)"
//	@Param			body	body		model.UpdateOrderInput	true	"New description and amount"
//	@Success		200		{object}	model.Order
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		403		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Failure		409		{object}	ErrorResponse	"Order is not PENDING"
//	@Failure		422		{object}	ErrorResponse
//	@Router			/orders/{id} [put]
func (h *OrderHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}

	var in model.UpdateOrderInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}

	order, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

// UpdateStatus muda o status de um pedido.
//
//	@Summary		Change order status
//	@Description	Roles: ADMIN, SALES, LOGISTICS.
//	@Description	Allowed transitions: PENDING→CONFIRMED|CANCELLED, CONFIRMED→PROCESSING|CANCELLED,
//	@Description	PROCESSING→SHIPPED|CANCELLED, SHIPPED→DELIVERED. DELIVERED and CANCELLED are final.
//	@Description	Who sets each status: CONFIRMED and CANCELLED: ADMIN, SALES.
//	@Description	PROCESSING, SHIPPED and DELIVERED: ADMIN, LOGISTICS.
//	@Tags			orders
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string							true	"Order ID (UUID)"
//	@Param			body	body		model.UpdateOrderStatusInput	true	"Target status"
//	@Success		200		{object}	model.Order
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		403		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Failure		409		{object}	ErrorResponse	"Transition not allowed"
//	@Failure		422		{object}	ErrorResponse	"Unknown status"
//	@Router			/orders/{id}/status [patch]
func (h *OrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}

	var in model.UpdateOrderStatusInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}

	p, _ := middleware.PrincipalFromContext(r.Context())
	order, err := h.svc.UpdateStatus(r.Context(), id, in.Status, p.Role)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

// Cancel cancela um pedido.
//
//	@Summary		Cancel an order
//	@Description	Roles: ADMIN, SALES.
//	@Description	Orders can be cancelled while PENDING, CONFIRMED or PROCESSING.
//	@Tags			orders
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"Order ID (UUID)"
//	@Success		200	{object}	model.Order
//	@Failure		400	{object}	ErrorResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		403	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		409	{object}	ErrorResponse	"Order cannot be cancelled"
//	@Router			/orders/{id}/cancel [post]
func (h *OrderHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}

	p, _ := middleware.PrincipalFromContext(r.Context())
	order, err := h.svc.Cancel(r.Context(), id, p.Role)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}
