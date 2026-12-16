package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/yuriykis/coffeeshop/pkg/logger"
)

const maxBodyBytes = 1 << 20

type commandItem struct {
	ItemType int `json:"item_type"`
}

type placeOrderRequest struct {
	CommandType     int           `json:"command_type"`
	OrderSource     int           `json:"order_source"`
	LoyaltyMemberID string        `json:"loyalty_member_id"`
	BaristaItems    []commandItem `json:"barista_items"`
	KitchenItems    []commandItem `json:"kitchen_items"`
}

type proxyHandler struct {
	l *logger.Logger
}

func newProxyHandler(l *logger.Logger) *proxyHandler {
	return &proxyHandler{l: l}
}

func (h *proxyHandler) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/api/item-types", h.getItemTypes)
	mux.HandleFunc("GET /v1/api/items-by-types/{types}", h.getItemsByTypes)
	mux.HandleFunc("POST /v1/api/orders", h.placeOrder)

	return mux
}

func (h *proxyHandler) getItemTypes(w http.ResponseWriter, _ *http.Request) {
	h.l.Info("parsed GetItemTypes request")
	w.WriteHeader(http.StatusOK)
}

func (h *proxyHandler) getItemsByTypes(
	w http.ResponseWriter,
	r *http.Request,
) {
	itemTypes, err := parseItemTypes(r.PathValue("types"))
	if err != nil {
		h.l.Error("parse item types: %s", err)
		http.Error(w, "invalid item types", http.StatusBadRequest)

		return
	}

	h.l.Info("parsed GetItemsByTypes request: item_types=%v", itemTypes)
	w.WriteHeader(http.StatusOK)
}

func (h *proxyHandler) placeOrder(w http.ResponseWriter, r *http.Request) {
	var req placeOrderRequest

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		h.l.Error("decode PlaceOrder body: %s", err)
		http.Error(w, "invalid request body", http.StatusBadRequest)

		return
	}

	h.l.Info("parsed PlaceOrder request: %+v", req)
	w.WriteHeader(http.StatusOK)
}

func parseItemTypes(raw string) ([]int, error) {
	var itemTypes []int

	for part := range strings.SplitSeq(raw, ",") {
		v, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("invalid item type %q: %w", part, err)
		}

		itemTypes = append(itemTypes, v)
	}

	return itemTypes, nil
}
