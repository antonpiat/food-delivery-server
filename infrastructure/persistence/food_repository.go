package persistence

import (
	"errors"
	"food-server/domain/entity"
	"food-server/domain/repository"
	"os"
	"strings"

	"gorm.io/gorm"
)

type FoodRepo struct {
	db *gorm.DB
}

func NewFoodRepository(db *gorm.DB) *FoodRepo {
	return &FoodRepo{db}
}

var _ repository.FoodRepository = &FoodRepo{}

func (r *FoodRepo) SaveFood(food *entity.Food) (*entity.Food, map[string]string) {
	dbErr := map[string]string{}
	food.FoodImage = os.Getenv("DO_SPACES_URL") + food.FoodImage

	err := r.db.Debug().Create(&food).Error
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "Duplicate") {
			dbErr["unique_title"] = "food title already taken"
			return nil, dbErr
		}
		dbErr["db_error"] = "database error"
		return nil, dbErr
	}
	return food, nil
}

func (r *FoodRepo) GetFood(id uint64) (*entity.Food, error) {
	var food entity.Food
	err := r.db.Debug().Where("id = ?", id).Take(&food).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("food not found")
		}
		return nil, errors.New("database error, please try again")
	}
	return &food, nil
}

func (r *FoodRepo) GetAllFood() ([]entity.Food, error) {
	var foods []entity.Food
	err := r.db.Debug().Limit(100).Order("created_at desc").Find(&foods).Error
	if err != nil {
		return nil, err
	}
	return foods, nil
}

func (r *FoodRepo) UpdateFood(food *entity.Food) (*entity.Food, map[string]string) {
	dbErr := map[string]string{}
	err := r.db.Debug().Save(&food).Error
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "Duplicate") {
			dbErr["unique_title"] = "title already taken"
			return nil, dbErr
		}
		dbErr["db_error"] = "database error"
		return nil, dbErr
	}
	return food, nil
}

func (r *FoodRepo) DeleteFood(id uint64) error {
	err := r.db.Debug().Where("id = ?", id).Delete(&entity.Food{}).Error
	if err != nil {
		return errors.New("database error, please try again")
	}
	return nil
}
