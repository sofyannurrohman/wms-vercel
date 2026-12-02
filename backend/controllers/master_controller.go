package controllers

import (
	"fmt"
	"io"
	"net/http"

	"trading-barang-vercel/backend/db"
	"trading-barang-vercel/backend/models"
	"trading-barang-vercel/backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// --- Product Controllers ---

func GetProducts(c *gin.Context) {
	status := c.Query("status") // "active", "trash", "all"
	query := db.DB

	if status == "trash" {
		query = query.Unscoped().Where("deleted_at IS NOT NULL")
	} else if status == "all" {
		query = query.Unscoped()
	}

	var products []models.Product
	if err := query.Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products"})
		return
	}
	c.JSON(http.StatusOK, products)
}

func CreateProduct(c *gin.Context) {
	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
		return
	}
	c.JSON(http.StatusCreated, product)
}

func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product
	if err := db.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db.DB.Save(&product)
	c.JSON(http.StatusOK, product)
}

func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	if err := db.DB.Delete(&models.Product{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete product"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

func RestoreProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product
	if err := db.DB.Unscoped().First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}
	if !product.DeletedAt.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Produk masih aktif"})
		return
	}

	// Cek apakah ada produk aktif lain yang menggunakan SKU ini
	var count int64
	db.DB.Model(&models.Product{}).Where("sku = ?", product.SKU).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tidak dapat memulihkan produk: SKU sudah digunakan oleh produk aktif lain"})
		return
	}

	if err := db.DB.Unscoped().Model(&product).Update("deleted_at", nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulihkan produk"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Produk berhasil dipulihkan", "product": product})
}

func UploadProductImage(c *gin.Context) {
	id := c.Param("id")

	// Cari produk
	var product models.Product
	if err := db.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}

	// Ambil file dari form
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File tidak ditemukan di request"})
		return
	}
	defer file.Close()

	// Validasi ukuran maks 2MB
	const maxImageSize = 2 * 1024 * 1024
	if header.Size > maxImageSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ukuran file melebihi 2MB"})
		return
	}

	// Baca konten file (dibatasi 2MB + 1 byte untuk mencegah payload berlebih)
	data, err := io.ReadAll(io.LimitReader(file, maxImageSize+1))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca file"})
		return
	}
	if len(data) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File kosong"})
		return
	}
	if len(data) > maxImageSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ukuran file melebihi 2MB"})
		return
	}

	// Validasi MIME type dari konten file
	mimeType := http.DetectContentType(data)
	allowed := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}
	ext, ok := allowed[mimeType]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format file tidak didukung. Gunakan JPG, PNG, atau WebP"})
		return
	}

	// Generate nama file unik
	shortUUID := uuid.New().String()[:8]
	filename := fmt.Sprintf("%d_%s%s", product.ID, shortUUID, ext)

	// Upload ke Vercel Blob (production) atau disk lokal (development)
	imageURL, err := utils.UploadProductImage(c.Request.Context(), filename, mimeType, data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan foto produk"})
		return
	}

	oldImageURL := product.ImageURL

	// Simpan URL ke database
	if err := db.DB.Model(&product).Update("image_url", imageURL).Error; err != nil {
		// Cleanup gambar baru jika update DB gagal
		utils.DeleteProductImage(c.Request.Context(), imageURL)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data foto"})
		return
	}

	// Hapus foto lama (best-effort) setelah DB berhasil diperbarui
	if oldImageURL != "" && oldImageURL != imageURL {
		utils.DeleteProductImage(c.Request.Context(), oldImageURL)
	}

	c.JSON(http.StatusOK, gin.H{"image_url": imageURL, "message": "Foto produk berhasil diperbarui"})
}

// --- Partner Controllers ---

func GetPartners(c *gin.Context) {
	var partners []models.Partner
	partnerType := c.Query("type") // Optional filter by type (client/supplier)
	status := c.Query("status")   // "active", "trash", "all"

	query := db.DB
	if status == "trash" {
		query = query.Unscoped().Where("deleted_at IS NOT NULL")
	} else if status == "all" {
		query = query.Unscoped()
	}

	if partnerType != "" {
		query = query.Where("type = ?", partnerType)
	}

	if err := query.Find(&partners).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch partners"})
		return
	}
	c.JSON(http.StatusOK, partners)
}

func CreatePartner(c *gin.Context) {
	var partner models.Partner
	if err := c.ShouldBindJSON(&partner); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.DB.Create(&partner).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create partner"})
		return
	}
	c.JSON(http.StatusCreated, partner)
}

func UpdatePartner(c *gin.Context) {
	id := c.Param("id")
	var partner models.Partner
	if err := db.DB.First(&partner, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Partner not found"})
		return
	}

	if err := c.ShouldBindJSON(&partner); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db.DB.Save(&partner)
	c.JSON(http.StatusOK, partner)
}

func DeletePartner(c *gin.Context) {
	id := c.Param("id")
	if err := db.DB.Delete(&models.Partner{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete partner"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Partner deleted successfully"})
}

func RestorePartner(c *gin.Context) {
	id := c.Param("id")
	var partner models.Partner
	if err := db.DB.Unscoped().First(&partner, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mitra tidak ditemukan"})
		return
	}
	if !partner.DeletedAt.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mitra masih aktif"})
		return
	}

	if err := db.DB.Unscoped().Model(&partner).Update("deleted_at", nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulihkan data mitra"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Mitra berhasil dipulihkan", "partner": partner})
}
