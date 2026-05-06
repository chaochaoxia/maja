package store

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// MySQLRepository 表示基于 GORM 的 MySQL 仓储实现。
type MySQLRepository struct {
	// db 表示当前仓储复用的底层数据库连接实例。
	db *gorm.DB
}

// OpenMySQL 打开 MySQL 连接并执行当前模型的自动迁移。
func OpenMySQL(dsn string) (Repository, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&RoomModel{}, &RoundResultModel{}, &MatchSummaryModel{}); err != nil {
		return nil, err
	}
	return &MySQLRepository{db: db}, nil
}

// SaveRoom 保存房间基础信息。
func (r *MySQLRepository) SaveRoom(model RoomModel) error {
	return r.db.Save(&model).Error
}

// SaveRoundResult 保存单局结果。
func (r *MySQLRepository) SaveRoundResult(model RoundResultModel) error {
	return r.db.Create(&model).Error
}

// ListRoundResults 读取指定房间已保存的全部单局结果。
func (r *MySQLRepository) ListRoundResults(roomCode string) ([]RoundResultModel, error) {
	var models []RoundResultModel
	if err := r.db.Where("room_code = ?", roomCode).Order("round_index asc").Find(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

// SaveMatchSummary 保存整场总结。
func (r *MySQLRepository) SaveMatchSummary(model MatchSummaryModel) error {
	return r.db.Create(&model).Error
}

// GetMatchSummary 读取指定房间最新保存的整场总结。
func (r *MySQLRepository) GetMatchSummary(roomCode string) (MatchSummaryModel, error) {
	var model MatchSummaryModel
	if err := r.db.Where("room_code = ?", roomCode).Order("id desc").First(&model).Error; err != nil {
		return MatchSummaryModel{}, err
	}
	return model, nil
}
