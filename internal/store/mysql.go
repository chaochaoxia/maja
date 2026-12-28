package store

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
		sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	}
	if err := db.AutoMigrate(
		&RoomModel{},
		&RoomRuntimeModel{},
		&RoundResultModel{},
		&MatchSummaryModel{},
		&SessionModel{},
		&RoundOpeningModel{},
		&RoundActionLogModel{},
		&UserModel{},
		&AuthSessionModel{},
		&FriendshipModel{},
		&DirectMessageModel{},
	); err != nil {
		return nil, err
	}
	if err := applyChineseComments(db); err != nil {
		return nil, err
	}
	return &MySQLRepository{db: db}, nil
}

func applyChineseComments(db *gorm.DB) error {
	tables := []struct {
		name    string
		comment string
	}{
		{"room_models", "房间"},
		{"room_runtime_models", "进行中的牌局"},
		{"session_models", "玩家登录会话"},
		{"round_result_models", "小局结算"},
		{"match_summary_models", "整场结算汇总"},
		{"round_opening_models", "小局开局快照"},
		{"round_action_log_models", "小局操作日志"},
		{"user_models", "注册用户"},
		{"auth_session_models", "用户认证会话"},
		{"friendship_models", "好友关系与申请"},
		{"direct_message_models", "好友私聊消息"},
	}
	for _, table := range tables {
		comment := strings.ReplaceAll(table.comment, "'", "''")
		if err := db.Exec("ALTER TABLE `" + table.name + "` COMMENT = '" + comment + "'").Error; err != nil {
			return err
		}
		if err := db.Exec("ALTER TABLE `" + table.name + "` MODIFY COLUMN `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键'").Error; err != nil {
			return err
		}
	}
	return nil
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

// ListAllRoomsIncludingDeleted 读取包括已关闭与软删除在内的全部房间记录（按主键倒序避免大字段 filesort）。
func (r *MySQLRepository) ListAllRoomsIncludingDeleted() ([]RoomModel, error) {
	var models []RoomModel
	if err := r.db.Unscoped().Order("id desc").Limit(200).Find(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

// ListRoomMetaByCodes 仅按需读取房号与玩法元数据，避免拉取大体积 seats_json。
func (r *MySQLRepository) ListRoomMetaByCodes(roomCodes []string) ([]AdminRoomMeta, error) {
	if len(roomCodes) == 0 {
		return nil, nil
	}
	var rows []AdminRoomMeta
	err := r.db.Unscoped().
		Model(&RoomModel{}).
		Select("room_code, join_code, rule_set").
		Where("room_code IN ?", roomCodes).
		Scan(&rows).Error
	return rows, err
}

// ListRoundResultsByRoomCodes 批量读取多个房间的单局结算结果，消除后台列表 N+1 查询。
func (r *MySQLRepository) ListRoundResultsByRoomCodes(roomCodes []string) ([]RoundResultModel, error) {
	if len(roomCodes) == 0 {
		return nil, nil
	}
	var models []RoundResultModel
	err := r.db.Where("room_code IN ?", roomCodes).Order("id asc").Find(&models).Error
	return models, err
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

// ListMatchSummariesByRoomCodes 批量读取指定房间的整场总结（按主键倒序）。
func (r *MySQLRepository) ListMatchSummariesByRoomCodes(roomCodes []string) ([]MatchSummaryModel, error) {
	if len(roomCodes) == 0 {
		return nil, nil
	}
	var models []MatchSummaryModel
	if err := r.db.Where("room_code IN ?", roomCodes).Order("id desc").Find(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

// SaveSession 保存玩家 token 与 playerID 的映射关系（单条 UPSERT，减少往返）。
func (r *MySQLRepository) SaveSession(model SessionModel) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "token"}},
		DoUpdates: clause.AssignmentColumns([]string{"player_id", "updated_at"}),
	}).Create(&model).Error
}

// ListSessions 读取当前已保存的全部会话映射。
func (r *MySQLRepository) ListSessions() ([]SessionModel, error) {
	var models []SessionModel
	if err := r.db.Order("id asc").Find(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

// SaveRoundOpening 保存一小局的开局快照。同一小局已有快照时不覆盖。
func (r *MySQLRepository) SaveRoundOpening(model RoundOpeningModel) error {
	var existing RoundOpeningModel
	err := r.db.Where("room_code = ? AND round_index = ?", model.RoomCode, model.RoundIndex).First(&existing).Error
	if err == nil {
		return nil
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	return r.db.Create(&model).Error
}

// GetRoundOpening 读取一小局的开局快照。
func (r *MySQLRepository) GetRoundOpening(roomCode string, roundIndex int) (RoundOpeningModel, error) {
	var model RoundOpeningModel
	err := r.db.Where("room_code = ? AND round_index = ?", roomCode, roundIndex).First(&model).Error
	if err != nil {
		return RoundOpeningModel{}, err
	}
	return model, nil
}

// CountRoundOpenings 高效统计已落库的可回放小局总数。
func (r *MySQLRepository) CountRoundOpenings() (int64, error) {
	var count int64
	err := r.db.Model(&RoundOpeningModel{}).Count(&count).Error
	return count, err
}

// ListAllRoundOpeningHeaders 按主键倒序读取超轻量开局列表头信息（仅提取昵称与座位号，不拉取 snapshot_json 与 Base64 头像）。
func (r *MySQLRepository) ListAllRoundOpeningHeaders(limit int) ([]AdminRoundOpeningHeader, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	var rows []AdminRoundOpeningHeader
	err := r.db.Model(&RoundOpeningModel{}).
		Select("id, room_code, round_index, JSON_EXTRACT(CONVERT(seats_json USING utf8mb4), '$[*].nickname') AS nicknames_json, JSON_EXTRACT(CONVERT(seats_json USING utf8mb4), '$[*].seatIndex') AS seat_indices_json, created_at").
		Order("id desc").
		Limit(limit).
		Scan(&rows).Error
	return rows, err
}

// AppendRoundAction 追加一条操作日志。
func (r *MySQLRepository) AppendRoundAction(model RoundActionLogModel) error {
	return r.db.Create(&model).Error
}

// ListRoundActions 按顺序读取一小局的操作日志。
func (r *MySQLRepository) ListRoundActions(roomCode string, roundIndex int) ([]RoundActionLogModel, error) {
	var models []RoundActionLogModel
	err := r.db.Where("room_code = ? AND round_index = ?", roomCode, roundIndex).Order("seq asc").Find(&models).Error
	return models, err
}

// MaxRoundActionSeq 返回一小局已经写入的最大日志序号。
func (r *MySQLRepository) MaxRoundActionSeq(roomCode string, roundIndex int) (int, error) {
	var seq int
	err := r.db.Model(&RoundActionLogModel{}).
		Where("room_code = ? AND round_index = ?", roomCode, roundIndex).
		Select("COALESCE(MAX(seq), 0)").
		Scan(&seq).Error
	return seq, err
}

// SaveUser 创建或更新用户信息。
func (r *MySQLRepository) SaveUser(model UserModel) error {
	var existing UserModel
	err := r.db.Where("user_id = ?", model.UserID).First(&existing).Error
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

// GetUserByID 按 userID 查询用户。
func (r *MySQLRepository) GetUserByID(userID string) (UserModel, error) {
	var model UserModel
	err := r.db.Where("user_id = ?", userID).First(&model).Error
	return model, err
}

// GetUserByUsername 按登录账号查询用户。
func (r *MySQLRepository) GetUserByUsername(username string) (UserModel, error) {
	var model UserModel
	err := r.db.Where("username = ?", username).First(&model).Error
	return model, err
}

// ListUsers 读取全部注册用户。
func (r *MySQLRepository) ListUsers() ([]UserModel, error) {
	var models []UserModel
	err := r.db.Order("id asc").Find(&models).Error
	return models, err
}

// SaveAuthSession 保存或更新认证会话。
func (r *MySQLRepository) SaveAuthSession(model AuthSessionModel) error {
	var existing AuthSessionModel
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

// GetAuthSession 按 token 查询认证会话。
func (r *MySQLRepository) GetAuthSession(token string) (AuthSessionModel, error) {
	var model AuthSessionModel
	err := r.db.Where("token = ?", token).First(&model).Error
	return model, err
}

// DeleteAuthSession 删除指定认证会话。
func (r *MySQLRepository) DeleteAuthSession(token string) error {
	return r.db.Where("token = ?", token).Delete(&AuthSessionModel{}).Error
}

// ListAuthSessions 读取全部认证会话。
func (r *MySQLRepository) ListAuthSessions() ([]AuthSessionModel, error) {
	var models []AuthSessionModel
	err := r.db.Order("id asc").Find(&models).Error
	return models, err
}

// SaveFriendship 新增或更新一条好友关系记录。
func (r *MySQLRepository) SaveFriendship(model FriendshipModel) (FriendshipModel, error) {
	if model.ID > 0 {
		if err := r.db.Save(&model).Error; err != nil {
			return FriendshipModel{}, err
		}
		return model, nil
	}
	var existing FriendshipModel
	err := r.db.Where("requester_id = ? AND addressee_id = ?", model.RequesterID, model.AddresseeID).First(&existing).Error
	if err == nil {
		existing.Status = model.Status
		if err := r.db.Save(&existing).Error; err != nil {
			return FriendshipModel{}, err
		}
		return existing, nil
	}
	if err := r.db.Create(&model).Error; err != nil {
		return FriendshipModel{}, err
	}
	return model, nil
}

// DeleteFriendship 删除指定方向的好友关系记录。
func (r *MySQLRepository) DeleteFriendship(requesterID string, addresseeID string) error {
	return r.db.Where("requester_id = ? AND addressee_id = ?", requesterID, addresseeID).Delete(&FriendshipModel{}).Error
}

// ListAllFriendships 读取全部好友关系记录。
func (r *MySQLRepository) ListAllFriendships() ([]FriendshipModel, error) {
	var models []FriendshipModel
	if err := r.db.Order("id asc").Find(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

// SaveDirectMessage 持久化一条好友私聊消息。
func (r *MySQLRepository) SaveDirectMessage(model DirectMessageModel) (DirectMessageModel, error) {
	if err := r.db.Create(&model).Error; err != nil {
		return DirectMessageModel{}, err
	}
	return model, nil
}

// ListDirectMessages 查询两名用户之间最近的私聊消息（按时间正序返回）。
func (r *MySQLRepository) ListDirectMessages(userA string, userB string, limit int) ([]DirectMessageModel, error) {
	if limit <= 0 {
		limit = 60
	}
	var models []DirectMessageModel
	err := r.db.
		Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)", userA, userB, userB, userA).
		Order("id desc").
		Limit(limit).
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(models)-1; i < j; i, j = i+1, j-1 {
		models[i], models[j] = models[j], models[i]
	}
	return models, nil
}

// MarkDirectMessagesRead 将某发送者发给当前用户的未读私聊标记为已读。
func (r *MySQLRepository) MarkDirectMessagesRead(senderID string, receiverID string, readAt time.Time) error {
	return r.db.Model(&DirectMessageModel{}).
		Where("sender_id = ? AND receiver_id = ? AND read_at IS NULL", senderID, receiverID).
		Update("read_at", readAt).Error
}

// ListRecentDirectMessagesForUser 读取与当前用户相关的最近私聊记录（用于汇总未读数与最近一条消息）。
func (r *MySQLRepository) ListRecentDirectMessagesForUser(userID string, limit int) ([]DirectMessageModel, error) {
	if limit <= 0 {
		limit = 300
	}
	var models []DirectMessageModel
	err := r.db.
		Where("sender_id = ? OR receiver_id = ?", userID, userID).
		Order("id desc").
		Limit(limit).
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	return models, nil
}
