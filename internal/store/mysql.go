package store

import (
	"database/sql"
	"fmt"

	mysqldriver "github.com/go-sql-driver/mysql"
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
	if err := ensureDatabase(dsn); err != nil {
		return nil, err
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&RoomModel{}, &RoomRuntimeModel{}, &RoundResultModel{}, &MatchSummaryModel{}, &SessionModel{}); err != nil {
		return nil, err
	}
	return &MySQLRepository{db: db}, nil
}

func ensureDatabase(dsn string) error {
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		return err
	}
	dbName := cfg.DBName
	if dbName == "" {
		return nil
	}
	quoted, err := quoteDatabaseName(dbName)
	if err != nil {
		return err
	}
	cfg.DBName = ""
	sqlDB, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	_, err = sqlDB.Exec("CREATE DATABASE IF NOT EXISTS " + quoted + " DEFAULT CHARACTER SET utf8mb4")
	return err
}

func quoteDatabaseName(name string) (string, error) {
	for _, char := range name {
		if (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') && (char < '0' || char > '9') && char != '_' {
			return "", fmt.Errorf("invalid database name %q", name)
		}
	}
	if name == "" {
		return "", fmt.Errorf("invalid database name")
	}
	return "`" + name + "`", nil
}

// SaveRoom 保存房间基础信息。
func (r *MySQLRepository) SaveRoom(model RoomModel) error {
	var existing RoomModel
	err := r.db.Where("room_code = ?", model.RoomCode).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return r.db.Create(&model).Error
		}
		return err
	}
	model.ID = existing.ID
	model.CreatedAt = existing.CreatedAt
	model.DeletedAt = existing.DeletedAt
	return r.db.Save(&model).Error
}

// ListRooms 读取当前已保存的全部房间基础信息。
func (r *MySQLRepository) ListRooms() ([]RoomModel, error) {
	var models []RoomModel
	if err := r.db.Order("room_code asc").Find(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

// DeleteRoom 删除指定房间基础信息。
func (r *MySQLRepository) DeleteRoom(roomCode string) error {
	return r.db.Where("room_code = ?", roomCode).Delete(&RoomModel{}).Error
}

// SaveRoomRuntime 保存指定房间当前运行态快照。
func (r *MySQLRepository) SaveRoomRuntime(model RoomRuntimeModel) error {
	var existing RoomRuntimeModel
	err := r.db.Where("room_code = ?", model.RoomCode).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return r.db.Create(&model).Error
		}
		return err
	}
	model.ID = existing.ID
	model.CreatedAt = existing.CreatedAt
	model.DeletedAt = existing.DeletedAt
	return r.db.Save(&model).Error
}

// GetRoomRuntime 读取指定房间最新保存的运行态快照。
func (r *MySQLRepository) GetRoomRuntime(roomCode string) (RoomRuntimeModel, error) {
	var model RoomRuntimeModel
	if err := r.db.Where("room_code = ?", roomCode).First(&model).Error; err != nil {
		return RoomRuntimeModel{}, err
	}
	return model, nil
}

// DeleteRoomRuntime 删除指定房间的运行态快照。
func (r *MySQLRepository) DeleteRoomRuntime(roomCode string) error {
	return r.db.Where("room_code = ?", roomCode).Delete(&RoomRuntimeModel{}).Error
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

// SaveSession 保存玩家 token 与 playerID 的映射关系。
func (r *MySQLRepository) SaveSession(model SessionModel) error {
	var existing SessionModel
	err := r.db.Where("token = ?", model.Token).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return r.db.Create(&model).Error
		}
		return err
	}
	model.ID = existing.ID
	model.CreatedAt = existing.CreatedAt
	return r.db.Save(&model).Error
}

// ListSessions 读取当前已保存的全部会话映射。
func (r *MySQLRepository) ListSessions() ([]SessionModel, error) {
	var models []SessionModel
	if err := r.db.Order("id asc").Find(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}
