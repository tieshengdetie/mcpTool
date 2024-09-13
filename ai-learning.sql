-- ----------------------------
-- 账号表
-- ----------------------------
DROP TABLE IF EXISTS `account`;
CREATE TABLE `account` (
   `id` int NOT NULL AUTO_INCREMENT primary key COMMENT '主键id',
   `username` varchar(50) UNIQUE NOT NULL COMMENT '用户名',
   `password` varchar(100) NOT null COMMENT '密码',
   `name` varchar(10) DEFAULT NULL COMMENT '真实姓名',
   `mobile` varchar(11) DEFAULT NULL COMMENT '手机号码',
   `email` varchar(50) DEFAULT NULL COMMENT '邮箱地址',
   `avatar` varchar(200) DEFAULT NULL COMMENT '用户头像',
   `is_admin` tinyint(4) DEFAULT 0 COMMENT '是否为超级管理员:0否,1是',
   `status` tinyint(4) DEFAULT 1 COMMENT '状态1是正常,0是禁用',
   `last_login_ip` varchar(30) COMMENT '最后登录ip地址',
   `last_login_date` timestamp(6) COMMENT '最后登录时间',
   `salt` varchar(10) COMMENT '密码盐',
   `token` varchar(300) DEFAULT NULL COMMENT 'token',
   `expire_time` timestamp DEFAULT NULL COMMENT 'token过期时间',
   `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
   `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
   `deleted_at` timestamp NULL DEFAULT NULL COMMENT '软删除时间',
   UNIQUE KEY `UK_username_deleted_at` (`username`,`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='后台管理用户';


CREATE TABLE `sync_learning_reports` (
     `record_id` int(11) NOT NULL COMMENT '记录ID',
     `correct_rate` float DEFAULT NULL COMMENT '正确率',
     `total_questions` int(11) DEFAULT NULL COMMENT '总题数',
     `correct_answers` int(11) DEFAULT NULL COMMENT '正确答案数',
     `knowledge_points_mastered` int(11) DEFAULT NULL COMMENT '掌握的知识点数量',
     `study_duration` int(11) DEFAULT NULL COMMENT '学习时长（以分钟为单位）',
     `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
     `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
     `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
     PRIMARY KEY (`record_id`),
     CONSTRAINT `fk_sync_learning_reports_record_id` FOREIGN KEY (`record_id`) REFERENCES `sync_practice_records` (`record_id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8;


CREATE TABLE `sync_practice_records` (
     `record_id` int(11) NOT NULL AUTO_INCREMENT COMMENT '记录ID',
     `user_id` int(11) NOT NULL COMMENT '用户ID',
     `subject_id` int(11) NOT NULL COMMENT '科目ID',
     `textbook_id` int(11) NOT NULL COMMENT '教材ID',
     `chapter_id` int(11) NOT NULL COMMENT '章节ID',
     `chapter_name` varchar(255) DEFAULT NULL COMMENT '章节名',
     `subchapter_id` int(11) DEFAULT NULL COMMENT '子章节ID',
     `subchapter_name` varchar(255) DEFAULT NULL COMMENT '子章节名',
     `knowledge_point_id` int(11) DEFAULT NULL COMMENT '知识点ID',
     `knowledge_point_name` varchar(255) DEFAULT NULL COMMENT '知识点名',
     `correct_rate` float DEFAULT NULL COMMENT '正确率',
     `total_questions` int(11) DEFAULT NULL COMMENT '总题数',
     `basic_questions` int(11) DEFAULT NULL COMMENT '基础题数',
     `intermediate_questions` int(11) DEFAULT NULL COMMENT '进阶题数',
     `advanced_questions` int(11) DEFAULT NULL COMMENT '拔高题数',
     `is_practiced` tinyint(1) DEFAULT '0' COMMENT '是否练习',
     `is_challenged` tinyint(1) DEFAULT '0' COMMENT '是否挑战',
     `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
     `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
     `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
     PRIMARY KEY (`record_id`),
     KEY `idx_practice_records` (`user_id`,`subject_id`,`textbook_id`,`chapter_id`,`subchapter_id`,`knowledge_point_id`)
) ENGINE=InnoDB AUTO_INCREMENT=46 DEFAULT CHARSET=utf8;


CREATE TABLE `sync_questions` (
    `question_id` varchar(255) NOT NULL COMMENT '题目ID',
    `record_id` int(11) NOT NULL COMMENT '记录ID',
    `level` enum('basic','intermediate','advanced') NOT NULL COMMENT '题目难度等级',
    `sequence` int(11) NOT NULL COMMENT '题目顺序',
    `structure` varchar(255) DEFAULT NULL COMMENT '题目结构',
    `type` varchar(255) DEFAULT NULL COMMENT '题型',
    `knowledge_point` varchar(255) DEFAULT NULL COMMENT '知识点',
    `score` decimal(5,2) DEFAULT NULL COMMENT '得分',
    `total_score` decimal(5,2) DEFAULT NULL COMMENT '题目总分',
    `response_time` int(11) DEFAULT NULL COMMENT '答题时长（秒）',
    PRIMARY KEY (`question_id`,`record_id`),
    KEY `record_id` (`record_id`),
    CONSTRAINT `sync_questions_ibfk_1` FOREIGN KEY (`record_id`) REFERENCES `sync_practice_records` (`record_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8;