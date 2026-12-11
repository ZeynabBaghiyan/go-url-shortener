package store

import (
	"UrlShortener/internal/domain"
	"UrlShortener/internal/shortcode"
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

type PostgresStore struct {
	db *gorm.DB
}

type linkModel struct {
	ID        uint   `gorm:"primaryKey;autoIncrement"`
	Code      string `gorm:"uniqueIndex"`
	URL       string `gorm:"uniqueIndex"`
	CreatedAt time.Time
}

func NewPostgresStore(db *gorm.DB) *PostgresStore {
	return &PostgresStore{
		db: db,
	}
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&linkModel{})
}

func toDomain(model linkModel) domain.Link {
	return domain.Link{
		Code:      model.Code,
		URL:       model.URL,
		CreatedAt: model.CreatedAt,
	}
}

func (p *PostgresStore) Create(ctx context.Context, url string) (domain.Link, error) {
	var existing linkModel

	err := p.db.WithContext(ctx).
		Where("url = ?", url).
		First(&existing).Error

	if err == nil {
		return toDomain(existing), nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Link{}, err
	}

	tx := p.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return domain.Link{}, tx.Error
	}

	link := linkModel{
		URL:       url,
		CreatedAt: time.Now().Truncate(time.Microsecond),
	}

	if err := tx.Create(&link).Error; err != nil {
		tx.Rollback()

		if errors.Is(err, gorm.ErrDuplicatedKey) {
			var existing linkModel

			err := p.db.WithContext(ctx).
				Where("url = ?", url).
				First(&existing).Error

			if err == nil {
				return toDomain(existing), nil
			}

			return domain.Link{}, err
		}

		return domain.Link{}, err
	}

	code, err := shortcode.Encode(int64(link.ID))
	if err != nil {
		tx.Rollback()
		return domain.Link{}, err
	}

	if err := tx.Model(&linkModel{}).
		Where("id = ?", link.ID).
		Update("code", code).Error; err != nil {
		tx.Rollback()
		return domain.Link{}, err
	}

	if err := tx.Commit().Error; err != nil {
		return domain.Link{}, err
	}

	link.Code = code
	return toDomain(link), nil
}

func (p *PostgresStore) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	var link linkModel

	err := p.db.WithContext(ctx).
		Where("code = ?", code).
		First(&link).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Link{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Link{}, err
	}
	return toDomain(link), nil
}
