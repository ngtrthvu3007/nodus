// Package link is the wiki-link module: backlinks, outgoing links, autocomplete, headings and relinking.
package link

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-nodus/internal/httpx"
	"go-nodus/internal/modules/auth"
	workspaceaccess "go-nodus/internal/modules/workspace"
)

type Handler struct {
	service *Service
	guard   *workspaceaccess.Guard
}

func NewHandler(service *Service, guard *workspaceaccess.Guard) *Handler {
	return &Handler{service: service, guard: guard}
}

// Routes by doc id check access in the service, once the doc's workspace is known.
func (handler *Handler) RegisterRoutes(router gin.IRouter) {
	router.GET("/docs/:id/links", httpx.ParseResourceID(httpx.ErrDocNotFound), handler.getDocLinks)
	router.GET("/docs/:id/headings", httpx.ParseResourceID(httpx.ErrDocNotFound), handler.getDocHeadings)
	router.GET("/workspaces/:workspaceId/docs/autocomplete", httpx.ParseWorkspaceID(), handler.guard.RequireRead(), handler.autocompleteTitles)
}

// @Summary	List the headings of a doc
// @Tags		link
// @Param		id	path		string	true	"Doc ID"	format(uuid)
// @Success	200	{object}	httpx.SuccessBody{data=[]heading}
// @Failure	401,404	{object}	httpx.ErrorBody
// @Security	BearerAuth
// @Router		/docs/{id}/headings [get]
func (handler *Handler) getDocHeadings(ginContext *gin.Context) {
	headings, err := handler.service.GetHeadings(
		ginContext.Request.Context(),
		auth.GetPrincipal(ginContext),
		httpx.GetResourceID(ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	httpx.WriteOK(ginContext, http.StatusOK, headings)
}

// @Summary	Get the backlinks and outgoing links of a doc
// @Tags		link
// @Param		id	path		string	true	"Doc ID"	format(uuid)
// @Success	200	{object}	httpx.SuccessBody{data=docLinks}
// @Failure	401,404	{object}	httpx.ErrorBody
// @Security	BearerAuth
// @Router		/docs/{id}/links [get]
func (handler *Handler) getDocLinks(ginContext *gin.Context) {
	links, err := handler.service.GetDocLinks(
		ginContext.Request.Context(),
		auth.GetPrincipal(ginContext),
		httpx.GetResourceID(ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	httpx.WriteOK(ginContext, http.StatusOK, links)
}

// @Summary	Suggest doc titles in a workspace for [[wiki-links]]
// @Tags		link
// @Param		workspaceId	path		string	true	"Workspace ID"	format(uuid)
// @Param		q			query		string	false	"Text contained in the title"
// @Success	200			{object}	httpx.SuccessBody{data=[]titleSuggestion}
// @Failure	401,404	{object}	httpx.ErrorBody
// @Security	BearerAuth
// @Router		/workspaces/{workspaceId}/docs/autocomplete [get]
func (handler *Handler) autocompleteTitles(ginContext *gin.Context) {
	suggestions, err := handler.service.AutocompleteTitles(
		ginContext.Request.Context(),
		httpx.GetWorkspaceID(ginContext),
		ginContext.Query("q"),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	httpx.WriteOK(ginContext, http.StatusOK, suggestions)
}
