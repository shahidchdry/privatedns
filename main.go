package main

import (
	"fmt"
	"log"
	"os"
	"net/http"
	"github.com/shahidchdry/privatedns/server"
	"github.com/spf13/cobra"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware(adminKey string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader != adminKey {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization key"})
			return
		}
        
        ctx.Next()
	}
}

func runServer(cmd *cobra.Command, args [] string) {
	port, _ := cmd.Flags().GetInt("port")
	fmt.Printf("🚀 Starting myapp on port %d...\n", port)
	adminKey := args[0]

	router := gin.Default()
	router.GET("/resolve/:domain", server.GetDomain)
	
	adminRoutes := router.Group("domain")
	adminRoutes.Use(AuthMiddleware(adminKey))
	adminRoutes.POST("/create", server.AddDomain)
	adminRoutes.POST("/update", server.UpdateDomain)
	adminRoutes.POST("/delete", server.DeleteDomain)
	
	address := fmt.Sprintf(":%d", port)
	if err := router.Run(address); err != nil {
		log.Fatalf("🔥 Failed to start server: %v", err)
	}
}

func main() {
	var rootCmd = &cobra.Command{
		Use:   "privat3dns",
		Short: "Private DNS server hosting",
		Long:  `A private DNS server for hosting your own Domain Name System, only for educational purposes!`,
		Args: cobra.ExactArgs(1),
		Run: runServer,
	}

	rootCmd.PersistentFlags().IntP("port", "p", 8080, "Port to run the application on")

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
