// Package doc is the doc module: create, read, update, move and delete docs.
package doc

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-nodus/internal/httpx"
	"go-nodus/internal/modules/auth"
	"go-nodus/internal/modules/tree"
	"go-nodus/internal/modules/workspace"
)

type Handler struct {
	service *Service
	guard   *workspace.Guard
}

func NewHandler(service *Service, guard *workspace.Guard) *Handler {
	return &Handler{service: service, guard: guard}
}

// Routes by doc id check access in the service, once the doc's workspace is known.
func (handler *Handler) RegisterRoutes(router gin.IRouter) {
	router.POST("/workspaces/:workspaceId/docs", httpx.ParseWorkspaceID(), handler.guard.RequireWrite(), httpx.ParseJSONBody[createDocRequest](), handler.createDoc)

	router.POST("/workspaces/:workspaceId/docs/import", httpx.ParseWorkspaceID(), handler.guard.RequireWrite(), httpx.ParseMultipartBody[importDocsRequest](maxImportRequestBytes), handler.importDocs)

	router.GET("/workspaces/:workspaceId/docs", httpx.ParseWorkspaceID(), handler.guard.RequireRead(), handler.searchDocs)

	doc := router.Group("/docs/:id", httpx.ParseResourceID(httpx.ErrDocNotFound))
	doc.GET("", handler.getDoc)
	doc.PUT("", httpx.ParseJSONBody[updateDocRequest](), handler.updateDoc)
	doc.PATCH("/title", httpx.ParseJSONBody[renameDocRequest](), handler.renameDoc)
	doc.PATCH("/move", httpx.ParseJSONBodyRequiringKeys[tree.MoveRequest]("parentId", "afterId"), handler.moveDoc)
	doc.DELETE("", handler.deleteDoc)
}

// @Summary	Create a doc
// @Tags		doc
// @Param		workspaceId	path		string				true	"Workspace ID"	format(uuid)
// @Param		body		body		createDocRequest	true	"Doc"
// @Success	201			{object}	httpx.SuccessBody{data=docResponse}
// @Failure	400,401,403,404,409	{object}	httpx.ErrorBody
// @Security	BearerAuth
// @Router		/workspaces/{workspaceId}/docs [post]
func (handler *Handler) createDoc(ginContext *gin.Context) {
	doc, err := handler.service.Create(
		ginContext.Request.Context(),
		httpx.GetWorkspaceID(ginContext),
		httpx.GetBody[createDocRequest](ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	httpx.WriteOK(ginContext, http.StatusCreated, doc)
}

// @Summary	Get a doc with the previous and next doc in reading order
// @Tags		doc
// @Param		id	path		string	true	"Doc ID"	format(uuid)
// @Success	200	{object}	httpx.SuccessBody{data=docDetail}
// @Failure	401,404	{object}	httpx.ErrorBody
// @Security	BearerAuth
// @Router		/docs/{id} [get]
func (handler *Handler) getDoc(ginContext *gin.Context) {
	doc, err := handler.service.Get(
		ginContext.Request.Context(),
		auth.GetPrincipal(ginContext),
		httpx.GetResourceID(ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	httpx.WriteOK(ginContext, http.StatusOK, doc)
}

// @Summary	Replace the content of a doc; 409 version_conflict if the version is stale
// @Tags		doc
// @Param		id			path		string				true	"Doc ID"	format(uuid)
// @Param		body		body		updateDocRequest	true	"Content and the version being edited"
// @Success	200			{object}	httpx.SuccessBody{data=docDetail}
// @Failure	400,401,403,404,409	{object}	httpx.ErrorBody
// @Security	BearerAuth
// @Router		/docs/{id} [put]
func (handler *Handler) updateDoc(ginContext *gin.Context) {
	doc, err := handler.service.Update(
		ginContext.Request.Context(),
		auth.GetPrincipal(ginContext),
		httpx.GetResourceID(ginContext),
		httpx.GetBody[updateDocRequest](ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	httpx.WriteOK(ginContext, http.StatusOK, doc)
}

// @Summary	Rename a doc
// @Tags		doc
// @Param		id			path		string				true	"Doc ID"	format(uuid)
// @Param		body		body		renameDocRequest	true	"Title"
// @Success	200			{object}	httpx.SuccessBody{data=docDetail}
// @Failure	400,401,403,404,409	{object}	httpx.ErrorBody
// @Security	BearerAuth
// @Router		/docs/{id}/title [patch]
func (handler *Handler) renameDoc(ginContext *gin.Context) {
	doc, err := handler.service.Rename(
		ginContext.Request.Context(),
		auth.GetPrincipal(ginContext),
		httpx.GetResourceID(ginContext),
		httpx.GetBody[renameDocRequest](ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	httpx.WriteOK(ginContext, http.StatusOK, doc)
}

// @Summary	Move a doc into a folder, under another doc, or to the root
// @Tags		doc
// @Param		id			path		string				true	"Doc ID"	format(uuid)
// @Param		body		body		tree.MoveRequest	true	"Target parent and position"
// @Success	200			{object}	httpx.SuccessBody{data=tree.Moved}
// @Failure	400,401,403,404,409	{object}	httpx.ErrorBody
// @Security	BearerAuth
// @Router		/docs/{id}/move [patch]
func (handler *Handler) moveDoc(ginContext *gin.Context) {
	moved, err := handler.service.Move(
		ginContext.Request.Context(),
		auth.GetPrincipal(ginContext),
		httpx.GetResourceID(ginContext),
		httpx.GetBody[tree.MoveRequest](ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	httpx.WriteOK(ginContext, http.StatusOK, moved)
}

// @Summary	Delete a doc and every doc under it
// @Tags		doc
// @Param		id	path	string	true	"Doc ID"	format(uuid)
// @Success	204
// @Failure	401,403,404	{object}	httpx.ErrorBody
// @Security	BearerAuth
// @Router		/docs/{id} [delete]
func (handler *Handler) deleteDoc(ginContext *gin.Context) {
	err := handler.service.Delete(
		ginContext.Request.Context(),
		auth.GetPrincipal(ginContext),
		httpx.GetResourceID(ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	ginContext.Status(http.StatusNoContent)
}
