package server

import (
    "fmt"
    "net/http"
    "errors"
    "github.com/shahidchdry/privatedns/registry"
    "github.com/gin-gonic/gin"
)

// request structs
type AddDomainRequest struct {
	Domain string `json:"domain" binding:"required"`
	Value  string `json:"value" binding:"required"`
	Type   string `json:"type" binding:"required"`
}

type UpdateDomainRequest struct {
	Domain  string `json:"domain" binding:"required"`
	Value   string `json:"value" binding:"required"`
	NewType string `json:"type" binding:"required"`
}

type DeleteDomainRequest struct {
	Domain string `json:"domain" binding:"required"`
}

func stringToEnum(dnType string) (uint8, error) {
	if dnType == "a" {
		return 0, nil
	} else if dnType == "aaaa" {
		return 1, nil
	} else if dnType == "cname" {
		return 2, nil
	} else {
		return 3, errors.New("Invalid domain type")
	}
	return 3, nil
}

func AddDomain(ctx *gin.Context) {
	var req AddDomainRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dnType, errCon := stringToEnum(req.Type)
	if errCon != nil {
		 ctx.JSON(http.StatusBadRequest, gin.H{"error":"Invalid DNS type"})
        return
	}

	err := registry.CreateDomain(req.Domain, req.Value, dnType)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Domain '%s' added successfully", req.Domain)})
}

func UpdateDomain(ctx *gin.Context) {
	var req UpdateDomainRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dnType, errCon := stringToEnum(req.NewType)
	if errCon != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error":"Invalid DNS type"})
	    return
	}
	    
	err := registry.UpdateDomain(req.Domain, req.Value, dnType)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Domain '%s' updated successfully", req.Domain)})
}

func DeleteDomain(ctx *gin.Context) {
	var req DeleteDomainRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := registry.DeleteDomain(req.Domain)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Domain '%s' deleted successfully", req.Domain)})
}
