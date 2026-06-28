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

func (r *URLRepository) FindByUserID(userID uint) ([]models.URL, error) {
	var urls []models.URL
	if err := r.db.Where("user_id = ?", userID).Order("created_at desc").Find(&urls).Error; err != nil {
		return nil, err
	}
	return urls, nil
}

func (r *URLRepository) IncrementClicks(short string) error {
	return r.db.Model(&models.URL{}).Where("short = ?", short).UpdateColumn("clicks", gorm.Expr("clicks + 1")).Error
}

// Delete only removes the record if it belongs to the given user, preventing
// cross-user deletion. Returns ErrRecordNotFound if not found or not owned.
func (r *URLRepository) Delete(short string, userID uint) error {
	result := r.db.Where("short = ? AND user_id = ?", short, userID).Delete(&models.URL{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
