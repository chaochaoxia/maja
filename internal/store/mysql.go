package store

import (
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

// MySQLRepository 表示基于 GORM 的 MySQL 仓储实现。
type MySQLRepository struct {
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

// SaveMatchSummary 保存整场总结。
func (r *MySQLRepository) SaveMatchSummary(model MatchSummaryModel) error {
    return r.db.Create(&model).Error
}
