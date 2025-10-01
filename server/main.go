package server

import (
	"net/http"
	"github.com/shahidchdry/privatedns/registry"
	"github.com/gin-gonic/gin"
)

func GetDomain(ctx *gin.Context) {
	domain := ctx.Param("domain")
	dn, dnType, errGet := registry.GetDomain(domain)
	if errGet != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": errGet.Error()})
		return
	}
	
	ctx.JSON(http.StatusOK, gin.H{
		"data": dn,
		"type": dnType,
	})
}
