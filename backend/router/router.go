package router

import (
	"log"
	"os"
	"strings"

	"trading-barang-vercel/backend/controllers"
	"trading-barang-vercel/backend/db"
	"trading-barang-vercel/backend/middleware"
	"trading-barang-vercel/backend/utils"

	"github.com/gin-gonic/gin"
)

// New initializes the database (once) and constructs the full Gin HTTP engine.
func New() *gin.Engine {
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	if strings.TrimSpace(os.Getenv("JWT_SECRET")) == "" {
		log.Println("WARNING: JWT_SECRET environment variable is not set; auth endpoints will reject token operations.")
	}

	db.InitDB()

	if strings.EqualFold(os.Getenv("AUTO_SEED"), "true") {
		db.RunAutoSeed()
	} else {
		// Ensure default users exist on a fresh database without overwriting existing passwords
		db.SeedActiveUsers(db.DB)
	}

	return BuildEngine()
}

// BuildEngine registers all middleware and routes without touching the database.
// Useful for unit testing routing and path rewriting cleanly.
func BuildEngine() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	auth := r.Group("/auth")
	{
		// NOTE: /auth/register has been intentionally removed.
		// User creation is managed by admins via POST /api/settings/users (requires authentication).
		auth.POST("/login", controllers.Login)
	}

	// Public shipment tracking (no authentication required, non-sensitive fields only)
	public := r.Group("/public")
	{
		public.GET("/track/:code", controllers.GetPublicTracking)
	}

	api := r.Group("/api")
	api.Use(middleware.AuthRequired())
	{
		// Dashboard stats (real data)
		api.GET("/dashboard", controllers.Dashboard)

		// Master Data - Products
		api.GET("/products", controllers.GetProducts)
		api.POST("/products", controllers.CreateProduct)
		api.PUT("/products/:id", controllers.UpdateProduct)
		api.DELETE("/products/:id", controllers.DeleteProduct)
		api.POST("/products/:id/restore", controllers.RestoreProduct)
		api.POST("/products/:id/image", controllers.UploadProductImage)

		// Master Data - Partners
		api.GET("/partners", controllers.GetPartners)
		api.POST("/partners", controllers.CreatePartner)
		api.PUT("/partners/:id", controllers.UpdatePartner)
		api.DELETE("/partners/:id", controllers.DeletePartner)
		api.POST("/partners/:id/restore", controllers.RestorePartner)

		// Inventory
		api.POST("/inventory/inbound", controllers.CreateInbound)
		api.POST("/inventory/adjustment", controllers.CreateAdjustment)
		api.GET("/inventory/stock-card/:product_id", controllers.GetStockCard)

		// Shipments & Delivery Tracking (Barang Keluar, Masuk Kembali, Tracking)
		api.GET("/shipments", controllers.GetShipments)
		api.POST("/shipments", controllers.CreateShipment)
		api.GET("/shipments/:id", controllers.GetShipmentDetail)
		api.POST("/shipments/:id/tracking", controllers.AddTrackingLog)
		api.POST("/shipments/:id/proof", controllers.UploadShipmentProof)
		api.POST("/shipments/:id/return", controllers.ReturnShipmentItems)
		api.POST("/shipments/:id/cancel", controllers.CancelShipment)

		// Vehicles & Fleet Management (Manajemen Kendaraan)
		api.GET("/vehicles", controllers.GetVehicles)
		api.POST("/vehicles", controllers.CreateVehicle)
		api.GET("/vehicles/:id", controllers.GetVehicleDetail)
		api.PUT("/vehicles/:id", controllers.UpdateVehicle)
		api.DELETE("/vehicles/:id", controllers.DeleteVehicle)
		api.POST("/vehicles/:id/restore", controllers.RestoreVehicle)
		api.POST("/vehicles/:id/maintenance", controllers.AddVehicleMaintenance)

		// Sales
		api.POST("/sales/invoice", controllers.CreateInvoice)
		api.GET("/sales/invoices", controllers.GetInvoices)
		api.GET("/sales/invoices/:id", controllers.GetInvoiceDetails)
		api.PUT("/sales/invoices/:id", controllers.UpdateInvoice)
		api.DELETE("/sales/invoices/:id", controllers.DeleteInvoice)
		api.POST("/sales/invoices/:id/restore", controllers.RestoreInvoice)

		// Reports
		api.GET("/reports/profit", controllers.GetProfitReport)
		api.GET("/reports/tax", controllers.GetTaxReport)

		// Settings
		api.GET("/settings/company", controllers.GetCompanyProfile)
		api.PUT("/settings/company", controllers.UpdateCompanyProfile)

		// Users (admin only)
		api.GET("/settings/users", middleware.RoleRequired("admin"), controllers.GetUsers)
		api.POST("/settings/users", middleware.RoleRequired("admin"), controllers.CreateUser)
		api.PUT("/settings/users/:id", middleware.RoleRequired("admin"), controllers.UpdateUser)
		api.DELETE("/settings/users/:id", middleware.RoleRequired("admin"), controllers.DeleteUser)
		api.POST("/settings/users/:id/restore", middleware.RoleRequired("admin"), controllers.RestoreUser)
	}

	// Serve local uploads only when running in local disk mode (without Vercel Blob)
	if !utils.UseVercelBlob() {
		r.Static("/uploads", "./uploads")
	}

	return r
}
