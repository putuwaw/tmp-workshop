package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/service"
)

type TransactionController struct {
	service service.TransactionService
}

func NewTransactionController(service service.TransactionService) *TransactionController {
	return &TransactionController{service: service}
}

func (ctrl *TransactionController) UploadCSV(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file is uploaded"})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open file"})
		return
	}
	defer f.Close()

	if err := ctrl.service.ProcessCSV(c.Request.Context(), f); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process CSV"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "CSV uploaded and processed successfully"})
}

func (ctrl *TransactionController) GetTransactions(c *gin.Context) {
	transactions, err := ctrl.service.GetTransactions(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch transactions"})
		return
	}

	c.JSON(http.StatusOK, transactions)
}

func (ctrl *TransactionController) GetVisualizationData(c *gin.Context) {
	data, err := ctrl.service.GetVisualizationData(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch visualization data"})
		return
	}

	c.JSON(http.StatusOK, data)
}
