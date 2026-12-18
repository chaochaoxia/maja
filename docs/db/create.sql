CREATE TABLE `room_models` (
                               `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
                               `room_code` varchar(32) DEFAULT NULL COMMENT '内部房间编码',
                               `join_code` varchar(6) DEFAULT NULL COMMENT '6位加入房号',
                               `owner_player_id` varchar(64) DEFAULT NULL COMMENT '房主玩家标识',
                               `total_rounds` bigint DEFAULT NULL COMMENT '预定总局数',
                               `current_round` bigint DEFAULT NULL COMMENT '当前小局序号',
                               `status` varchar(32) DEFAULT NULL COMMENT '房间状态：waiting、playing、finished、closed',
                               `solo` tinyint(1) DEFAULT NULL COMMENT '是否按单人满座计分',
                               `rule_set` varchar(32) DEFAULT NULL COMMENT '玩法类型：classic、hongzhong',
                               `seats_json` longblob COMMENT '座位快照',
                               `created_at` datetime(3) DEFAULT NULL COMMENT '创建时间',
                               `updated_at` datetime(3) DEFAULT NULL COMMENT '更新时间',
                               `deleted_at` datetime(3) DEFAULT NULL COMMENT '软删除时间',
                               PRIMARY KEY (`id`),
                               UNIQUE KEY `uni_room_models_room_code` (`room_code`),
                               UNIQUE KEY `uni_room_models_join_code` (`join_code`),
                               KEY `idx_room_models_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='房间';

CREATE TABLE `room_runtime_models` (
                                       `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
                                       `room_code` varchar(32) DEFAULT NULL COMMENT '内部房间编码',
                                       `round_json` longblob COMMENT '当前小局完整状态',
                                       `timeout_deadline_at` datetime(3) DEFAULT NULL COMMENT '超时截止时间',
                                       `timeout_seconds` bigint DEFAULT NULL COMMENT '超时秒数',
                                       `timeout_action` varchar(32) DEFAULT NULL COMMENT '超时后自动执行的动作',
                                       `timeout_version` bigint DEFAULT NULL COMMENT '超时计划版本号',
                                       `created_at` datetime(3) DEFAULT NULL COMMENT '创建时间',
                                       `updated_at` datetime(3) DEFAULT NULL COMMENT '更新时间',
                                       `deleted_at` datetime(3) DEFAULT NULL COMMENT '软删除时间',
                                       PRIMARY KEY (`id`),
                                       UNIQUE KEY `uni_room_runtime_models_room_code` (`room_code`),
                                       KEY `idx_room_runtime_models_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='进行中的牌局';

CREATE TABLE `session_models` (
                                  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
                                  `token` varchar(128) DEFAULT NULL COMMENT '重连凭证',
                                  `player_id` varchar(64) DEFAULT NULL COMMENT '玩家标识',
                                  `created_at` datetime(3) DEFAULT NULL COMMENT '创建时间',
                                  `updated_at` datetime(3) DEFAULT NULL COMMENT '更新时间',
                                  PRIMARY KEY (`id`),
                                  UNIQUE KEY `uni_session_models_token` (`token`),
                                  KEY `idx_session_models_player_id` (`player_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='玩家登录会话';

CREATE TABLE `round_result_models` (
                                       `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
                                       `room_code` varchar(32) DEFAULT NULL COMMENT '内部房间编码',
                                       `round_index` bigint DEFAULT NULL COMMENT '小局序号',
                                       `result_json` longblob COMMENT '结算结果',
                                       `created_at` datetime(3) DEFAULT NULL COMMENT '创建时间',
                                       PRIMARY KEY (`id`),
                                       KEY `idx_round_result_models_room_code` (`room_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='小局结算';

CREATE TABLE `match_summary_models` (
                                        `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
                                        `room_code` varchar(32) DEFAULT NULL COMMENT '内部房间编码',
                                        `summary_json` longblob COMMENT '整场汇总',
                                        `created_at` datetime(3) DEFAULT NULL COMMENT '创建时间',
                                        PRIMARY KEY (`id`),
                                        KEY `idx_match_summary_models_room_code` (`room_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='整场结算汇总';

CREATE TABLE `round_opening_models` (
                                        `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
                                        `room_code` varchar(32) DEFAULT NULL COMMENT '内部房间编码',
                                        `round_index` bigint DEFAULT NULL COMMENT '小局序号',
                                        `snapshot_json` longblob COMMENT '发牌结束后的完整牌局',
                                        `seats_json` longblob COMMENT '开局时的座位和昵称',
                                        `created_at` datetime(3) DEFAULT NULL COMMENT '创建时间',
                                        PRIMARY KEY (`id`),
                                        UNIQUE KEY `idx_round_opening` (`room_code`,`round_index`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='小局开局快照';

CREATE TABLE `round_action_log_models` (
                                           `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
                                           `room_code` varchar(32) DEFAULT NULL COMMENT '内部房间编码',
                                           `round_index` bigint DEFAULT NULL COMMENT '小局序号',
                                           `seq` bigint DEFAULT NULL COMMENT '本小局内的顺序号',
                                           `seat_index` bigint DEFAULT NULL COMMENT '座位序号，系统事件为-1',
                                           `player_id` varchar(64) DEFAULT NULL COMMENT '玩家标识',
                                           `nickname` varchar(64) DEFAULT NULL COMMENT '当时的昵称',
                                           `source` varchar(16) DEFAULT NULL COMMENT '来源：player玩家、timeout超时、system系统',
                                           `action` varchar(32) DEFAULT NULL COMMENT '动作类型',
                                           `tile` varchar(8) DEFAULT NULL COMMENT '相关的牌',
                                           `reaction_window_id` varchar(64) DEFAULT NULL COMMENT '响应窗口标识',
                                           `accepted` tinyint(1) DEFAULT NULL COMMENT '是否接受',
                                           `reject_reason` varchar(255) DEFAULT NULL COMMENT '拒绝原因',
                                           `detail` varchar(64) DEFAULT NULL COMMENT '补充说明',
                                           `created_at` datetime(3) DEFAULT NULL COMMENT '创建时间',
                                           PRIMARY KEY (`id`),
                                           UNIQUE KEY `idx_round_action` (`room_code`,`round_index`,`seq`),
                                           KEY `idx_round_action_lookup` (`room_code`,`round_index`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='小局操作日志';
