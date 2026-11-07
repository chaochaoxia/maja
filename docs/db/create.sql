CREATE TABLE `room_models` (
                               `id` bigint unsigned NOT NULL AUTO_INCREMENT,
                               `room_code` varchar(32) DEFAULT NULL,
                               `join_code` varchar(6) DEFAULT NULL,
                               `owner_player_id` varchar(64) DEFAULT NULL,
                               `total_rounds` bigint DEFAULT NULL,
                               `current_round` bigint DEFAULT NULL,
                               `status` varchar(32) DEFAULT NULL,
                               `solo` tinyint(1) DEFAULT NULL,
                               `seats_json` longblob,
                               `created_at` datetime(3) DEFAULT NULL,
                               `updated_at` datetime(3) DEFAULT NULL,
                               `deleted_at` datetime(3) DEFAULT NULL,
                               PRIMARY KEY (`id`),
                               UNIQUE KEY `uni_room_models_room_code` (`room_code`),
                               UNIQUE KEY `uni_room_models_join_code` (`join_code`),
                               KEY `idx_room_models_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `room_runtime_models` (
                                       `id` bigint unsigned NOT NULL AUTO_INCREMENT,
                                       `room_code` varchar(32) DEFAULT NULL,
                                       `round_json` longblob,
                                       `timeout_deadline_at` datetime(3) DEFAULT NULL,
                                       `timeout_seconds` bigint DEFAULT NULL,
                                       `timeout_action` varchar(32) DEFAULT NULL,
                                       `timeout_version` bigint DEFAULT NULL,
                                       `created_at` datetime(3) DEFAULT NULL,
                                       `updated_at` datetime(3) DEFAULT NULL,
                                       `deleted_at` datetime(3) DEFAULT NULL,
                                       PRIMARY KEY (`id`),
                                       UNIQUE KEY `uni_room_runtime_models_room_code` (`room_code`),
                                       KEY `idx_room_runtime_models_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `session_models` (
                                  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
                                  `token` varchar(128) DEFAULT NULL,
                                  `player_id` varchar(64) DEFAULT NULL,
                                  `created_at` datetime(3) DEFAULT NULL,
                                  `updated_at` datetime(3) DEFAULT NULL,
                                  PRIMARY KEY (`id`),
                                  UNIQUE KEY `uni_session_models_token` (`token`),
                                  KEY `idx_session_models_player_id` (`player_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `round_result_models` (
                                       `id` bigint unsigned NOT NULL AUTO_INCREMENT,
                                       `room_code` varchar(32) DEFAULT NULL,
                                       `round_index` bigint DEFAULT NULL,
                                       `result_json` longblob,
                                       `created_at` datetime(3) DEFAULT NULL,
                                       PRIMARY KEY (`id`),
                                       KEY `idx_round_result_models_room_code` (`room_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `match_summary_models` (
                                        `id` bigint unsigned NOT NULL AUTO_INCREMENT,
                                        `room_code` varchar(32) DEFAULT NULL,
                                        `summary_json` longblob,
                                        `created_at` datetime(3) DEFAULT NULL,
                                        PRIMARY KEY (`id`),
                                        KEY `idx_match_summary_models_room_code` (`room_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;