package repositories

import (
	"url-shortner/internal/models"

	"gorm.io/gorm"
)

type URLRepository struct {
	db *gorm.DB
}

func NewURLRepository(db *gorm.DB) *URLRepository {
	return &URLRepository{db: db}
}

func (r *URLRepository) Create(url *models.URL) error {
	return r.db.Create(url).Error
}

func (r *URLRepository) FindByShort(short string) (*models.URL, error) {
	var url models.URL
	if err := r.db.Where("short = ?", short).First(&url).Error; err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *URLRepository) FindAll() ([]models.URL, error) {
	var urls []models.URL
	if err := r.db.Order("created_at desc").Find(&urls).Error; err != nil {
		return nil, err
	}
	return urls, nil
}

func (r *URLRepository) IncrementClicks(short string) error {
	return r.db.Model(&models.URL{}).Where("short = ?", short).UpdateColumn("clicks", gorm.Expr("clicks + 1")).Error
}

func (r *URLRepository) Delete(short string) error {
	return r.db.Where("short = ?", short).Delete(&models.URL{}).Error
}
