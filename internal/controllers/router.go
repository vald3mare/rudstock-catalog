package controllers

import (
	"net/http"

	"github.com/vald3mare/Rudstock/catalog/internal/controllers/card"
	"github.com/vald3mare/Rudstock/catalog/internal/controllers/category"
)

func NewRouter(
	publicCards *card.PublicCardHandler,
	adminCards *card.AdminCardHandler,
	publicCategories *category.PublicCategoryHandler,
	adminCategories *category.AdminCategoryHandler,
	requireAdmin func(http.Handler) http.Handler,
) http.Handler {
	mux := http.NewServeMux()
	adminMux := http.NewServeMux()

	// public
	mux.HandleFunc("GET /categories", publicCategories.List)
	mux.HandleFunc("GET /cards", publicCards.List)
	mux.HandleFunc("GET /cards/{id}", publicCards.Get)

	// admin
	adminMux.HandleFunc("POST /admin/cards", adminCards.Create)
	adminMux.HandleFunc("PATCH /admin/cards/{id}", adminCards.Update)
	adminMux.HandleFunc("DELETE /admin/cards/{id}", adminCards.Delete)
	adminMux.HandleFunc("POST /admin/categories", adminCategories.Create)
	adminMux.HandleFunc("PATCH /admin/categories/{id}", adminCategories.Update)
	adminMux.HandleFunc("DELETE /admin/categories/{id}", adminCategories.Delete)

	// всё под /admin/ сначала проходит авторизацию, потом ищет маршрут в adminMux;
	// пути в adminMux полные, поэтому StripPrefix не нужен. Публичные ручки без неё
	mux.Handle("/admin/", requireAdmin(adminMux))

	return mux
}
