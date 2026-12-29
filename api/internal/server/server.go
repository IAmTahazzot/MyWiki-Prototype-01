package server

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxRequestBody = 1 << 20

type API struct {
	db         *sql.DB
	apiToken   string
	corsOrigin string
}

func New(db *sql.DB, apiToken, corsOrigin string) *API {
	return &API{db: db, apiToken: apiToken, corsOrigin: corsOrigin}
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /api/v1/categories", a.listCategories)
	mux.HandleFunc("POST /api/v1/categories", a.createCategory)
	mux.HandleFunc("GET /api/v1/categories/{id}", a.getCategory)
	mux.HandleFunc("PUT /api/v1/categories/{id}", a.updateCategory)
	mux.HandleFunc("DELETE /api/v1/categories/{id}", a.deleteCategory)
	mux.HandleFunc("GET /api/v1/entries", a.listEntries)
	mux.HandleFunc("POST /api/v1/entries", a.createEntry)
	mux.HandleFunc("GET /api/v1/entries/{id}", a.getEntry)
	mux.HandleFunc("PUT /api/v1/entries/{id}", a.updateEntry)
	mux.HandleFunc("DELETE /api/v1/entries/{id}", a.deleteEntry)
	return a.cors(a.authenticate(mux))
}

func (a *API) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		header := r.Header.Get("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) ||
			subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(header, prefix)), []byte(a.apiToken)) != 1 {
			writeError(w, http.StatusUnauthorized, "unauthorized", "A valid bearer token is required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin == a.corsOrigin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type category struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type entry struct {
	ID         string    `json:"id"`
	CategoryID *string   `json:"categoryId"`
	Title      *string   `json:"title"`
	Body       string    `json:"body"`
	Tags       []string  `json:"tags"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	if err := a.db.PingContext(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable", "Database connection is unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) listCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.QueryContext(r.Context(), `
		SELECT id::text, name, created_at, updated_at
		FROM categories ORDER BY lower(name), id`)
	if err != nil {
		internalError(w, "list categories", err)
		return
	}
	defer rows.Close()
	categories := make([]category, 0)
	for rows.Next() {
		var item category
		if err := rows.Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt); err != nil {
			internalError(w, "read category", err)
			return
		}
		categories = append(categories, item)
	}
	if err := rows.Err(); err != nil {
		internalError(w, "read categories", err)
		return
	}
	writeJSON(w, http.StatusOK, categories)
}

func (a *API) createCategory(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	request.Name = strings.TrimSpace(request.Name)
	if len([]rune(request.Name)) == 0 || len([]rune(request.Name)) > 100 {
		writeError(w, http.StatusBadRequest, "invalid_name", "Name must contain 1 to 100 characters")
		return
	}
	var item category
	err := a.db.QueryRowContext(r.Context(), `
		INSERT INTO categories (name) VALUES ($1)
		RETURNING id::text, name, created_at, updated_at`, request.Name).
		Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "category_exists", "A category with this name already exists")
			return
		}
		internalError(w, "create category", err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (a *API) getCategory(w http.ResponseWriter, r *http.Request) {
	var item category
	err := a.db.QueryRowContext(r.Context(), `
		SELECT id::text, name, created_at, updated_at FROM categories WHERE id = $1`,
		r.PathValue("id")).Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "Category not found")
		return
	}
	if err != nil {
		if isInvalidUUID(err) {
			writeError(w, http.StatusBadRequest, "invalid_id", "Category ID must be a UUID")
			return
		}
		internalError(w, "get category", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) updateCategory(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	request.Name = strings.TrimSpace(request.Name)
	if len([]rune(request.Name)) == 0 || len([]rune(request.Name)) > 100 {
		writeError(w, http.StatusBadRequest, "invalid_name", "Name must contain 1 to 100 characters")
		return
	}
	var item category
	err := a.db.QueryRowContext(r.Context(), `
		UPDATE categories SET name = $1, updated_at = now() WHERE id = $2
		RETURNING id::text, name, created_at, updated_at`, request.Name, r.PathValue("id")).
		Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "Category not found")
		return
	}
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "category_exists", "A category with this name already exists")
			return
		}
		if isInvalidUUID(err) {
			writeError(w, http.StatusBadRequest, "invalid_id", "Category ID must be a UUID")
			return
		}
		internalError(w, "update category", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) deleteCategory(w http.ResponseWriter, r *http.Request) {
	result, err := a.db.ExecContext(r.Context(), `DELETE FROM categories WHERE id = $1`, r.PathValue("id"))
	if err != nil {
		if isInvalidUUID(err) {
			writeError(w, http.StatusBadRequest, "invalid_id", "Category ID must be a UUID")
			return
		}
		internalError(w, "delete category", err)
		return
	}
	if writeNotFoundUnlessDeleted(w, result, err, "Category not found") {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listEntries(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := pagination(w, r)
	if !ok {
		return
	}
	orderBy, err := entryOrder(r.URL.Query().Get("sort"), r.URL.Query().Get("order"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_sort", err.Error())
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	tag := normalizeTag(r.URL.Query().Get("tag"))
	categoryID := r.URL.Query().Get("category_id")
	if categoryID != "" && !validUUID(categoryID) {
		writeError(w, http.StatusBadRequest, "invalid_category_id", "category_id must be a UUID")
		return
	}

	conditions := make([]string, 0, 3)
	args := make([]any, 0, 5)
	addArg := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}
	if query != "" {
		placeholder := addArg(query)
		conditions = append(conditions, fmt.Sprintf("(e.search_vector @@ websearch_to_tsquery('simple', %s) OR e.tags @> ARRAY[lower(%s)]::text[])", placeholder, placeholder))
	}
	if tag != "" {
		conditions = append(conditions, fmt.Sprintf("e.tags @> ARRAY[%s]::text[]", addArg(tag)))
	}
	if categoryID != "" {
		conditions = append(conditions, fmt.Sprintf("e.category_id = %s", addArg(categoryID)))
	}
	sqlQuery := `
		SELECT e.id::text, e.category_id::text, e.title, e.body, to_json(e.tags)::text, e.created_at, e.updated_at
		FROM entries e
		LEFT JOIN categories c ON c.id = e.category_id`
	if len(conditions) != 0 {
		sqlQuery += " WHERE " + strings.Join(conditions, " AND ")
	}
	sqlQuery += " ORDER BY " + orderBy + " LIMIT " + addArg(limit) + " OFFSET " + addArg(offset)
	rows, err := a.db.QueryContext(r.Context(), sqlQuery, args...)
	if err != nil {
		internalError(w, "list entries", err)
		return
	}
	defer rows.Close()
	entries := make([]entry, 0)
	for rows.Next() {
		item, err := scanEntry(rows)
		if err != nil {
			internalError(w, "read entry", err)
			return
		}
		entries = append(entries, item)
	}
	if err := rows.Err(); err != nil {
		internalError(w, "read entries", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":  entries,
		"limit":  limit,
		"offset": offset,
	})
}

func entryOrder(sortBy, direction string) (string, error) {
	sortBy = strings.ToLower(strings.TrimSpace(sortBy))
	if sortBy == "" {
		sortBy = "recent"
	}
	direction = strings.ToLower(strings.TrimSpace(direction))
	if direction == "" {
		direction = "asc"
		if sortBy == "recent" {
			direction = "desc"
		}
	}
	if direction != "asc" && direction != "desc" {
		return "", errors.New("order must be asc or desc")
	}

	switch sortBy {
	case "recent":
		return "e.updated_at " + strings.ToUpper(direction) + ", e.id", nil
	case "category":
		return "lower(c.name) " + strings.ToUpper(direction) + " NULLS LAST, e.updated_at DESC, e.id", nil
	case "tag":
		return "(SELECT min(tag) FROM unnest(e.tags) AS tag) " + strings.ToUpper(direction) + " NULLS LAST, e.updated_at DESC, e.id", nil
	default:
		return "", errors.New("sort must be recent, category, or tag")
	}
}

func (a *API) createEntry(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeEntryInput(w, r)
	if !ok {
		return
	}
	var item entry
	row := a.db.QueryRowContext(r.Context(), `
		INSERT INTO entries (category_id, title, body, tags)
		VALUES ($1, $2, $3, $4)
		RETURNING id::text, category_id::text, title, body, to_json(tags)::text, created_at, updated_at`,
		request.CategoryID, request.Title, request.Body, request.Tags)
	item, err := scanEntry(row)
	if err != nil {
		if isForeignKeyViolation(err) {
			writeError(w, http.StatusBadRequest, "invalid_category_id", "Category does not exist")
			return
		}
		internalError(w, "create entry", err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (a *API) getEntry(w http.ResponseWriter, r *http.Request) {
	item, err := a.findEntry(r, r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "Entry not found")
		return
	}
	if err != nil {
		if isInvalidUUID(err) {
			writeError(w, http.StatusBadRequest, "invalid_id", "Entry ID must be a UUID")
			return
		}
		internalError(w, "get entry", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) updateEntry(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeEntryInput(w, r)
	if !ok {
		return
	}
	var item entry
	row := a.db.QueryRowContext(r.Context(), `
		UPDATE entries SET category_id = $1, title = $2, body = $3, tags = $4, updated_at = now()
		WHERE id = $5
		RETURNING id::text, category_id::text, title, body, to_json(tags)::text, created_at, updated_at`,
		request.CategoryID, request.Title, request.Body, request.Tags, r.PathValue("id"))
	item, err := scanEntry(row)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "Entry not found")
		return
	}
	if err != nil {
		if isInvalidUUID(err) {
			writeError(w, http.StatusBadRequest, "invalid_id", "Entry ID must be a UUID")
			return
		}
		if isForeignKeyViolation(err) {
			writeError(w, http.StatusBadRequest, "invalid_category_id", "Category does not exist")
			return
		}
		internalError(w, "update entry", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) deleteEntry(w http.ResponseWriter, r *http.Request) {
	result, err := a.db.ExecContext(r.Context(), `DELETE FROM entries WHERE id = $1`, r.PathValue("id"))
	if err != nil {
		if isInvalidUUID(err) {
			writeError(w, http.StatusBadRequest, "invalid_id", "Entry ID must be a UUID")
			return
		}
		internalError(w, "delete entry", err)
		return
	}
	if writeNotFoundUnlessDeleted(w, result, err, "Entry not found") {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type entryInput struct {
	CategoryID *string  `json:"categoryId"`
	Title      *string  `json:"title"`
	Body       string   `json:"body"`
	Tags       []string `json:"tags"`
}

func decodeEntryInput(w http.ResponseWriter, r *http.Request) (entryInput, bool) {
	var request entryInput
	if !decodeJSON(w, r, &request) {
		return request, false
	}
	request.Body = strings.TrimSpace(request.Body)
	if request.Body == "" {
		writeError(w, http.StatusBadRequest, "invalid_body", "Body is required")
		return request, false
	}
	if request.Title != nil {
		title := strings.TrimSpace(*request.Title)
		if len([]rune(title)) > 200 {
			writeError(w, http.StatusBadRequest, "invalid_title", "Title must be at most 200 characters")
			return request, false
		}
		if title == "" {
			request.Title = nil
		} else {
			request.Title = &title
		}
	}
	if request.CategoryID != nil && *request.CategoryID != "" && !validUUID(*request.CategoryID) {
		writeError(w, http.StatusBadRequest, "invalid_category_id", "categoryId must be a UUID or null")
		return request, false
	}
	if request.CategoryID != nil && *request.CategoryID == "" {
		request.CategoryID = nil
	}
	tags, err := normalizeTags(request.Tags)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_tags", err.Error())
		return request, false
	}
	request.Tags = tags
	return request, true
}

func (a *API) findEntry(r *http.Request, id string) (entry, error) {
	row := a.db.QueryRowContext(r.Context(), `
		SELECT id::text, category_id::text, title, body, to_json(tags)::text, created_at, updated_at
		FROM entries WHERE id = $1`, id)
	return scanEntry(row)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEntry(row rowScanner) (entry, error) {
	var item entry
	var tagsJSON string
	if err := row.Scan(&item.ID, &item.CategoryID, &item.Title, &item.Body, &tagsJSON, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return item, err
	}
	if err := json.Unmarshal([]byte(tagsJSON), &item.Tags); err != nil {
		return item, fmt.Errorf("decode entry tags: %w", err)
	}
	return item, nil
}

func normalizeTags(tags []string) ([]string, error) {
	if len(tags) > 30 {
		return nil, errors.New("At most 30 tags are allowed")
	}
	result := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, value := range tags {
		tag := normalizeTag(value)
		if tag == "" {
			continue
		}
		if len([]rune(tag)) > 50 {
			return nil, errors.New("Tags must be at most 50 characters")
		}
		if strings.ContainsAny(tag, " \t\r\n") {
			return nil, errors.New("Tags cannot contain whitespace")
		}
		if _, ok := seen[tag]; !ok {
			seen[tag] = struct{}{}
			result = append(result, tag)
		}
	}
	return result, nil
}

func normalizeTag(tag string) string {
	return strings.ToLower(strings.TrimLeft(strings.TrimSpace(tag), "#"))
}

func pagination(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	limit, offset := 20, 0
	var err error
	if value := r.URL.Query().Get("limit"); value != "" {
		limit, err = strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 100 {
			writeError(w, http.StatusBadRequest, "invalid_limit", "limit must be between 1 and 100")
			return 0, 0, false
		}
	}
	if value := r.URL.Query().Get("offset"); value != "" {
		offset, err = strconv.Atoi(value)
		if err != nil || offset < 0 {
			writeError(w, http.StatusBadRequest, "invalid_offset", "offset must be zero or greater")
			return 0, 0, false
		}
	}
	return limit, offset, true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON with known fields")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body must contain a single JSON value")
		return false
	}
	return true
}

func writeNotFoundUnlessDeleted(w http.ResponseWriter, result sql.Result, err error, message string) bool {
	if err != nil {
		internalError(w, "delete record", err)
		return true
	}
	count, err := result.RowsAffected()
	if err != nil {
		internalError(w, "check deleted record", err)
		return true
	}
	if count == 0 {
		writeError(w, http.StatusNotFound, "not_found", message)
		return true
	}
	return false
}

func validUUID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	for i, char := range value {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			continue
		}
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')) {
			return false
		}
	}
	return true
}

func isUniqueViolation(err error) bool {
	return postgresErrorCode(err) == "23505"
}

func isForeignKeyViolation(err error) bool {
	return postgresErrorCode(err) == "23503"
}

func isInvalidUUID(err error) bool {
	return postgresErrorCode(err) == "22P02"
}

func postgresErrorCode(err error) string {
	type sqlStater interface {
		SQLState() string
	}
	var stateErr sqlStater
	if errors.As(err, &stateErr) {
		return stateErr.SQLState()
	}
	return ""
}

func internalError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	writeError(w, http.StatusInternalServerError, "internal_error", "An internal server error occurred")
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}
