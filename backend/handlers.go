package main

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/goose-org/catalog-lib/catalog"
	"github.com/goose-org/catalog-lib/scoring"
	"github.com/goose-org/catalog-lib/spec"
)

func ok(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"success": true, "data": data})
}

func fail(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"success": false, "error": msg})
}

func failWith(c *gin.Context, status int, msg string, details any) {
	c.JSON(status, gin.H{"success": false, "error": msg, "details": details})
}

// respondErr writes the error response and reports whether err was non-nil.
func respondErr(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, catalog.ErrNotFound) {
		fail(c, http.StatusNotFound, "api not found")
	} else {
		fail(c, http.StatusInternalServerError, err.Error())
	}
	return true
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// specToAPISpec converts an authoritative parse result into the stored APISpec.
func specToAPISpec(p *spec.ParsedSpec) *catalog.APISpec {
	return &catalog.APISpec{
		Raw:           p.Raw,
		Format:        string(p.FileFormat),
		Title:         p.Title,
		Version:       p.Version,
		Description:   p.Description,
		EndpointCount: p.EndpointCount,
		EndpointLabel: p.EndpointLabel,
	}
}

// parseSpecAPI parses a raw specification and returns the extracted metadata.
// It is the catalogue's single source of truth for spec parsing — the frontend
// upload preview and the create handler both rely on lib/spec, never on a
// client-side parser.
func parseSpecAPI(c *gin.Context) {
	var in struct {
		Raw      string `json:"raw"`
		Filename string `json:"filename"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if strings.TrimSpace(in.Raw) == "" {
		fail(c, http.StatusBadRequest, "spec content is empty")
		return
	}
	parsed, err := spec.ParseSpec(in.Raw, in.Filename)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, http.StatusOK, parsed)
}

func listAPIs(store catalog.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		apis, err := store.List(c.Request.Context())
		if err != nil {
			fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		ok(c, http.StatusOK, apis)
	}
}

func getAPI(store catalog.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		api, err := store.Get(c.Request.Context(), c.Param("id"))
		if respondErr(c, err) {
			return
		}
		ok(c, http.StatusOK, api)
	}
}

func createAPI(store catalog.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in catalog.CreateAPIInput
		if err := c.ShouldBindJSON(&in); err != nil {
			fail(c, http.StatusBadRequest, "invalid JSON body: "+err.Error())
			return
		}
		if errs := catalog.Validate(in); len(errs) > 0 {
			failWith(c, http.StatusBadRequest, "validation failed", errs)
			return
		}
		// A spec on the wire is treated as untrusted raw bytes: the server
		// re-parses it and derives type/title/version/endpoints itself, so
		// the client can't influence the fields the scoring engine reads.
		source := catalog.SourceSelfService
		apiType := in.Type
		var specOut *catalog.APISpec
		if in.Spec != nil && strings.TrimSpace(in.Spec.Raw) != "" {
			parsed, err := spec.ParseSpec(in.Spec.Raw, "spec."+in.Spec.Format)
			if err != nil {
				failWith(c, http.StatusBadRequest, "spec parse failed",
					gin.H{"spec": err.Error()})
				return
			}
			source = catalog.SourceLegacyUpload
			apiType = parsed.APIType
			specOut = specToAPISpec(parsed)
		}
		api := catalog.API{
			ID:          catalog.BuildAPIID(in.Name, in.Owner, in.Environment),
			Name:        in.Name,
			Type:        apiType,
			Owner:       in.Owner,
			DataType:    in.DataType,
			Environment: in.Environment,
			Description: in.Description,
			Lifecycle:   in.Lifecycle,
			Source:      source,
			Spec:        specOut,
			CreatedAt:   time.Now().UTC().Format(time.RFC3339),
		}
		api.Quality = scoring.Score(api).Score
		if err := store.Create(c.Request.Context(), api); err != nil {
			if errors.Is(err, catalog.ErrDuplicate) {
				fail(c, http.StatusConflict, err.Error())
				return
			}
			fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		ok(c, http.StatusCreated, api)
	}
}

func updateAPI(store catalog.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		existing, err := store.Get(c.Request.Context(), c.Param("id"))
		if respondErr(c, err) {
			return
		}
		var in catalog.UpdateAPIInput
		if err := c.ShouldBindJSON(&in); err != nil {
			fail(c, http.StatusBadRequest, "invalid JSON body: "+err.Error())
			return
		}
		updated := *existing
		if in.DataType != nil {
			updated.DataType = *in.DataType
		}
		if in.Description != nil {
			updated.Description = *in.Description
		}
		if in.Lifecycle != nil {
			updated.Lifecycle = *in.Lifecycle
		}
		if in.Type != nil {
			updated.Type = *in.Type
		}
		if in.Spec != nil {
			spec := *in.Spec
			updated.Spec = &spec
		}
		if in.Quality != nil {
			updated.Quality = *in.Quality
		} else {
			updated.Quality = scoring.Score(updated).Score
		}
		if err := store.Update(c.Request.Context(), updated); err != nil {
			fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		ok(c, http.StatusOK, updated)
	}
}

func deleteAPI(store catalog.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		if respondErr(c, store.Delete(c.Request.Context(), c.Param("id"))) {
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func scoreAPI(store catalog.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		api, err := store.Get(c.Request.Context(), c.Param("id"))
		if respondErr(c, err) {
			return
		}
		ok(c, http.StatusOK, scoring.Score(*api))
	}
}

func catalogInfoAPI(store catalog.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		api, err := store.Get(c.Request.Context(), c.Param("id"))
		if respondErr(c, err) {
			return
		}
		c.Data(http.StatusOK, "text/yaml; charset=utf-8", []byte(catalog.BuildCatalogInfoYAML(*api)))
	}
}
