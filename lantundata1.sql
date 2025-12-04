/*
 Navicat Premium Data Transfer

 Source Server         : lttest
 Source Server Type    : MySQL
 Source Server Version : 50651
 Source Host           : 175.178.194.13:3306
 Source Schema         : lantundata

 Target Server Type    : MySQL
 Target Server Version : 50651
 File Encoding         : 65001

 Date: 04/12/2025 15:09:27
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for hh_induction
-- ----------------------------
DROP TABLE IF EXISTS `hh_induction`;
CREATE TABLE `hh_induction`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `uid` bigint(20) NOT NULL,
  `oid` bigint(20) NOT NULL,
  `cid` bigint(20) NOT NULL,
  `wid` bigint(20) NULL DEFAULT 0,
  `channel` tinyint(4) NULL DEFAULT 0,
  `state` tinyint(4) NULL DEFAULT 0,
  `interviewTime` datetime(3) NULL DEFAULT NULL,
  `interviewAddress` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `interviewLinkman` varchar(60) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `interviewLinkTel` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `interviewRemark` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `arriveTime` datetime(3) NULL DEFAULT NULL,
  `qualifiedTime` datetime(3) NULL DEFAULT NULL,
  `unqualifiedReason` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `entryTime` datetime(3) NULL DEFAULT NULL,
  `entryAddress` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `entryLinkman` varchar(60) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `entryLinkTel` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `entryRemark` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `entryNum` bigint(20) NULL DEFAULT 0,
  `recommenderId` bigint(20) NULL DEFAULT 0,
  `quitTime` datetime(3) NULL DEFAULT NULL,
  `quitReason` varchar(60) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `quitType` tinyint(4) NULL DEFAULT 0,
  `quitRemark` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `isShare` tinyint(4) NULL DEFAULT 0,
  `shareId` bigint(20) NULL DEFAULT 0,
  `signStatus` tinyint(4) NULL DEFAULT 0,
  `remark` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_hh_induction_recommender_id`(`recommenderId`) USING BTREE,
  INDEX `idx_hh_induction_occupation_id`(`oid`) USING BTREE,
  INDEX `idx_hh_induction_client_id`(`cid`) USING BTREE,
  INDEX `idx_hh_induction_merchant_id`(`wid`) USING BTREE,
  INDEX `idx_hh_induction_entry_time`(`entryTime`) USING BTREE,
  INDEX `idx_hh_induction_user_id`(`uid`) USING BTREE,
  INDEX `idx_hh_induction_channel`(`channel`) USING BTREE,
  INDEX `idx_hh_induction_state`(`state`) USING BTREE,
  INDEX `idx_hh_induction_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of hh_induction
-- ----------------------------

-- ----------------------------
-- Table structure for hh_induction_log
-- ----------------------------
DROP TABLE IF EXISTS `hh_induction_log`;
CREATE TABLE `hh_induction_log`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `uid` bigint(20) NULL DEFAULT 0,
  `inductionId` bigint(20) NULL DEFAULT 0,
  `managerId` bigint(20) NULL DEFAULT 0,
  `state` tinyint(4) NULL DEFAULT 0,
  `info` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `channel` bigint(20) NULL DEFAULT 0,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of hh_induction_log
-- ----------------------------

-- ----------------------------
-- Table structure for lt_ai_knowledge
-- ----------------------------
DROP TABLE IF EXISTS `lt_ai_knowledge`;
CREATE TABLE `lt_ai_knowledge`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  `knowledge_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `name` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `description` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `type` tinyint(4) NULL DEFAULT NULL,
  `valid_type` tinyint(4) NULL DEFAULT NULL,
  `valid_start_time` bigint(20) NULL DEFAULT NULL,
  `valid_end_time` bigint(20) NULL DEFAULT NULL,
  `valid_state` tinyint(4) NULL DEFAULT NULL,
  `knowledge_create_time` datetime(3) NULL DEFAULT NULL,
  `staff_id` bigint(20) NULL DEFAULT 0,
  `staff_account_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_merchant_knowledge`(`knowledge_id`) USING BTREE,
  INDEX `idx_lt_ai_knowledge_staff_id`(`staff_id`) USING BTREE,
  INDEX `idx_lt_ai_knowledge_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_ai_knowledge_merchant_id`(`merchant_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_ai_knowledge
-- ----------------------------

-- ----------------------------
-- Table structure for lt_banner
-- ----------------------------
DROP TABLE IF EXISTS `lt_banner`;
CREATE TABLE `lt_banner`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL,
  `title` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `image_url` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `link_type` tinyint(4) NOT NULL DEFAULT 1,
  `link_url` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `sort` int(11) NOT NULL DEFAULT 0,
  `status` tinyint(4) NOT NULL DEFAULT 1,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_lt_banner_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_status_sort`(`sort`, `status`) USING BTREE,
  INDEX `idx_lt_banner_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_banner
-- ----------------------------

-- ----------------------------
-- Table structure for lt_client
-- ----------------------------
DROP TABLE IF EXISTS `lt_client`;
CREATE TABLE `lt_client`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `name` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `short` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `type` tinyint(4) NOT NULL,
  `state` tinyint(4) NULL DEFAULT 0,
  `source` tinyint(4) NULL DEFAULT 1,
  `is_inside` tinyint(4) NULL DEFAULT 1,
  `province` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `city` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `area` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `address` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `contacts` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `mobile` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `position` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `email` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `phone_number` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `profile` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `photo` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `org_id` bigint(20) NULL DEFAULT NULL,
  `uid` bigint(20) NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_client_name`(`name`) USING BTREE,
  INDEX `idx_lt_client_org_id`(`org_id`) USING BTREE,
  INDEX `idx_lt_client_uid`(`uid`) USING BTREE,
  INDEX `idx_lt_client_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_client
-- ----------------------------
INSERT INTO `lt_client` VALUES (1, '腾讯科技有限公司', '腾讯', 1, 2, 1, 1, '广东省', '深圳市', '南山区', '深南大道10000号腾讯大厦', '李经理', '13800138001', '招聘主管', 'hr@tencent.com', '0755-88888888', '中国领先的互联网增值服务提供商之一', '', 1, 1, '2025-10-30 10:29:53', '2025-10-30 10:35:02', '2025-11-28 13:42:34');

-- ----------------------------
-- Table structure for lt_config
-- ----------------------------
DROP TABLE IF EXISTS `lt_config`;
CREATE TABLE `lt_config`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `value` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `description` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `merchant_id` bigint(20) NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_config_name`(`name`) USING BTREE,
  INDEX `idx_lt_config_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_config_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_config
-- ----------------------------

-- ----------------------------
-- Table structure for lt_department
-- ----------------------------
DROP TABLE IF EXISTS `lt_department`;
CREATE TABLE `lt_department`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `parent_id` bigint(20) NULL DEFAULT 0,
  `ancestors` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT '',
  `name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `code` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `type` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT 'business',
  `leader_id` bigint(20) NULL DEFAULT NULL,
  `sort` bigint(20) NULL DEFAULT 0,
  `status` tinyint(4) NULL DEFAULT 1,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_lt_department_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_department_merchant_id`(`merchant_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_department
-- ----------------------------
INSERT INTO `lt_department` VALUES (1, 0, '0', '蓝豚集团', 'ROOT', 'normal', NULL, 0, 1, '2025-10-29 13:01:39', '2025-10-29 13:01:39', '2025-11-28 13:42:31', 1);

-- ----------------------------
-- Table structure for lt_industry
-- ----------------------------
DROP TABLE IF EXISTS `lt_industry`;
CREATE TABLE `lt_industry`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `pid` bigint(20) NULL DEFAULT 0,
  `type` tinyint(4) NULL DEFAULT 1,
  `label_id` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `sort` bigint(20) NULL DEFAULT 0,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_lt_industry_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_industry_p_id`(`pid`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_industry
-- ----------------------------
INSERT INTO `lt_industry` VALUES (1, '互联网/电子商务', 0, 2, '', 1, '2025-10-30 10:34:14', '2025-10-30 10:34:14', '2025-11-28 13:42:36');

-- ----------------------------
-- Table structure for lt_interview_scene
-- ----------------------------
DROP TABLE IF EXISTS `lt_interview_scene`;
CREATE TABLE `lt_interview_scene`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `occupation_id` bigint(20) NOT NULL,
  `name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `address` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `contact` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `contact_phone` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `is_default` tinyint(4) NULL DEFAULT 0,
  `remark` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_lt_interview_scene_occupation_id`(`occupation_id`) USING BTREE,
  INDEX `idx_lt_interview_scene_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_interview_scene
-- ----------------------------

-- ----------------------------
-- Table structure for lt_interview_time
-- ----------------------------
DROP TABLE IF EXISTS `lt_interview_time`;
CREATE TABLE `lt_interview_time`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `interview_scene_id` bigint(20) NOT NULL,
  `repeat_type` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT 'once',
  `week_days` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `specific_dates` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `start_time` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `end_time` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `max_persons` bigint(20) NULL DEFAULT 0,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_lt_interview_time_interview_scene_id`(`interview_scene_id`) USING BTREE,
  INDEX `idx_lt_interview_time_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_interview_time
-- ----------------------------

-- ----------------------------
-- Table structure for lt_login_log
-- ----------------------------
DROP TABLE IF EXISTS `lt_login_log`;
CREATE TABLE `lt_login_log`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `manage_id` bigint(20) NULL DEFAULT NULL,
  `username` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `ip` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `location` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `device` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `status` tinyint(4) NULL DEFAULT 1,
  `message` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_lt_login_log_manage_id`(`manage_id`) USING BTREE,
  INDEX `idx_lt_login_log_created_at`(`created_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_login_log
-- ----------------------------

-- ----------------------------
-- Table structure for lt_manage
-- ----------------------------
DROP TABLE IF EXISTS `lt_manage`;
CREATE TABLE `lt_manage`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `username` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `password` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `real_name` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `mobile` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `email` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `avatar` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `gender` tinyint(4) NULL DEFAULT 0,
  `id_card` varchar(18) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `status` tinyint(4) NULL DEFAULT 1,
  `dept_id` bigint(20) NULL DEFAULT NULL,
  `employee_no` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `remark` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_manage_username`(`username`) USING BTREE,
  UNIQUE INDEX `idx_lt_manage_mobile`(`mobile`) USING BTREE,
  INDEX `idx_lt_manage_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_manage_merchant_id`(`merchant_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_manage
-- ----------------------------
INSERT INTO `lt_manage` VALUES (1, 'admin', '$2a$10$7frshpKTwOyUy2Xuqyu8IOF5IyjHqLwBaYmgl87W9wTnbHg0HG0ue', '超级管理员', '13800138000', '', '', 0, '', 1, NULL, 'ADMIN001', '', '2025-10-29 13:01:39', '2025-10-29 13:01:39', '2025-11-28 13:42:30', 1);

-- ----------------------------
-- Table structure for lt_manage_dept_position
-- ----------------------------
DROP TABLE IF EXISTS `lt_manage_dept_position`;
CREATE TABLE `lt_manage_dept_position`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `manage_id` bigint(20) NOT NULL,
  `dept_id` bigint(20) NOT NULL,
  `position_id` bigint(20) NULL DEFAULT NULL,
  `is_main` tinyint(4) NULL DEFAULT 0,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_manage_dept_position
-- ----------------------------

-- ----------------------------
-- Table structure for lt_manage_role
-- ----------------------------
DROP TABLE IF EXISTS `lt_manage_role`;
CREATE TABLE `lt_manage_role`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `manage_id` bigint(20) NOT NULL,
  `role_id` bigint(20) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_manage_role`(`manage_id`, `role_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_manage_role
-- ----------------------------
INSERT INTO `lt_manage_role` VALUES (1, 1, 1, '2025-11-28 13:42:32');

-- ----------------------------
-- Table structure for lt_manage_token
-- ----------------------------
DROP TABLE IF EXISTS `lt_manage_token`;
CREATE TABLE `lt_manage_token`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `manage_id` bigint(20) NOT NULL,
  `token` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `token_type` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT 'access',
  `device_type` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `ip` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `user_agent` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `expires_at` datetime(3) NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_manage_token_token`(`token`) USING BTREE,
  INDEX `idx_lt_manage_token_manage_id`(`manage_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 19 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_manage_token
-- ----------------------------
INSERT INTO `lt_manage_token` VALUES (1, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTgwMjI3MSwibmJmIjoxNzYxNzE1ODcxLCJpYXQiOjE3NjE3MTU4NzF9.O23v18TKYcfq9geOqVral8rag6uIYcr7iNANCNp3X4Y', 'access', '', '::1', '', '2025-10-30 13:31:11.042', '2025-10-29 13:31:11');
INSERT INTO `lt_manage_token` VALUES (2, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTgwMjI4MiwibmJmIjoxNzYxNzE1ODgyLCJpYXQiOjE3NjE3MTU4ODJ9.SwyIL89jfJXuUOTANjCwC3Z__b0Ct5SkevuH9tvDod0', 'access', '', '::1', '', '2025-10-30 13:31:22.584', '2025-10-29 13:31:23');
INSERT INTO `lt_manage_token` VALUES (3, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTgwMzA1MiwibmJmIjoxNzYxNzE2NjUyLCJpYXQiOjE3NjE3MTY2NTJ9.9ulou0nc72VG9Mn9y_1u5hH7KInyQ4dK06GW68iu7js', 'access', '', '::1', '', '2025-10-30 13:44:12.978', '2025-10-29 13:44:13');
INSERT INTO `lt_manage_token` VALUES (4, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTgwMzUwNywibmJmIjoxNzYxNzE3MTA3LCJpYXQiOjE3NjE3MTcxMDd9.5cEPieXuo4iXkozcKDK6hZY2JywwBAtJqOYK7dhlNYI', 'access', '', '::1', '', '2025-10-30 13:51:47.742', '2025-10-29 13:51:48');
INSERT INTO `lt_manage_token` VALUES (5, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTgwMzc0NCwibmJmIjoxNzYxNzE3MzQ0LCJpYXQiOjE3NjE3MTczNDR9.xGsOZEeVyGKPnlJdh-CGp-PdVWAdS2b4EIs3m65mB_8', 'access', '', '::1', '', '2025-10-30 13:55:44.872', '2025-10-29 13:55:45');
INSERT INTO `lt_manage_token` VALUES (6, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTgwNTQ2MywibmJmIjoxNzYxNzE5MDYzLCJpYXQiOjE3NjE3MTkwNjN9.cjNDZI1852TTWPjmYXAeEWXLLaLLcYQnKP1S5CwbBfM', 'access', '', '::1', '', '2025-10-30 14:24:23.463', '2025-10-29 14:24:23');
INSERT INTO `lt_manage_token` VALUES (7, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTgwNzQ5NiwibmJmIjoxNzYxNzIxMDk2LCJpYXQiOjE3NjE3MjEwOTZ9.w7w_FeZjaOQYIHfIh7KGKDzRMAa6n8CSKJ0h0xIM_q0', 'access', '', '::1', '', '2025-10-30 14:58:16.312', '2025-10-29 14:58:16');
INSERT INTO `lt_manage_token` VALUES (8, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTgwOTExNywibmJmIjoxNzYxNzIyNzE3LCJpYXQiOjE3NjE3MjI3MTd9.OQDgKykUo7bG9GnGKL6GEFjGGV58X-UJ0Y5DQqrCFMs', 'access', '', '::1', '', '2025-10-30 15:25:17.522', '2025-10-29 15:25:18');
INSERT INTO `lt_manage_token` VALUES (9, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTg3MzgyMywibmJmIjoxNzYxNzg3NDIzLCJpYXQiOjE3NjE3ODc0MjN9.IENQx-9uRZd3fopyxqUYqLdGKi2WszeQpYipN1F0feM', 'access', '', '::1', '', '2025-10-31 09:23:43.547', '2025-10-30 09:23:44');
INSERT INTO `lt_manage_token` VALUES (10, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTg3NTgxNiwibmJmIjoxNzYxNzg5NDE2LCJpYXQiOjE3NjE3ODk0MTZ9.SasQEwHE0QnD4yZVqNbkJ9HuXe-H4LPOdaMyPVxxEss', 'access', '', '::1', '', '2025-10-31 09:56:56.127', '2025-10-30 09:56:56');
INSERT INTO `lt_manage_token` VALUES (11, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTg3NzQ2NiwibmJmIjoxNzYxNzkxMDY2LCJpYXQiOjE3NjE3OTEwNjZ9.1mR7CC9w6Z_Xu8ghzNWLR-irhH_RRl76zmWCF6vzMxw', 'access', '', '::1', '', '2025-10-31 10:24:26.987', '2025-10-30 10:24:27');
INSERT INTO `lt_manage_token` VALUES (12, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTg4NDc5MiwibmJmIjoxNzYxNzk4MzkyLCJpYXQiOjE3NjE3OTgzOTJ9.0OI3k8IKtSN3M1z7iFchizsz9sXHP53Gl1lGYqlZ1G4', 'access', '', '::1', '', '2025-10-31 12:26:32.745', '2025-10-30 12:26:33');
INSERT INTO `lt_manage_token` VALUES (13, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MTk4MzI4NCwibmJmIjoxNzYxODk2ODg0LCJpYXQiOjE3NjE4OTY4ODR9.7TCzkduJFwKsG0mnAWsXrLcvLWnCqpajOacBWaZIZzY', 'access', '', '::1', '', '2025-11-01 15:48:04.353', '2025-10-31 15:48:04');
INSERT INTO `lt_manage_token` VALUES (14, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MjIxNzkyNCwibmJmIjoxNzYyMTMxNTI0LCJpYXQiOjE3NjIxMzE1MjR9.DEPH-fBp0eHpUOPyIbcd2VC5ye0w7gejbyLs-V7lBow', 'access', '', '::1', '', '2025-11-04 08:58:44.059', '2025-11-03 08:58:44');
INSERT INTO `lt_manage_token` VALUES (15, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2MjQxNDI3MCwibmJmIjoxNzYyMzI3ODcwLCJpYXQiOjE3NjIzMjc4NzB9.epRw7gL7YhcyxNRbNqvE-YR-UeGzD8hwzpAzzzZLe6Y', 'access', '', '::1', '', '2025-11-06 15:31:10.869', '2025-11-05 15:31:11');
INSERT INTO `lt_manage_token` VALUES (16, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2NDE0ODgwMiwibmJmIjoxNzY0MDYyNDAyLCJpYXQiOjE3NjQwNjI0MDJ9.AH0k19IhJm6bbCfHSuErhmxejJ6Xwtm-Uow2D91p4IA', 'access', '', '::1', '', '2025-11-26 17:20:02.030', '2025-11-25 17:20:02');
INSERT INTO `lt_manage_token` VALUES (17, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2NDIyNjkyNiwibmJmIjoxNzY0MTQwNTI2LCJpYXQiOjE3NjQxNDA1MjZ9.-7_NczopO3_LhY1c2qqUqVueZn_IHNmfaIUAkCHzz0M', 'access', '', '::1', '', '2025-11-27 15:02:06.825', '2025-11-26 15:02:07');
INSERT INTO `lt_manage_token` VALUES (18, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJtYW5hZ2VfaWQiOjEsImV4cCI6MTc2NDI5MTM4MSwibmJmIjoxNzY0MjA0OTgxLCJpYXQiOjE3NjQyMDQ5ODF9.LhcgSDuKfBywOvhcGstXXUHhpcXU7MrxNPWy-YwwH8c', 'access', '', '::1', '', '2025-11-28 08:56:21.643', '2025-11-27 08:56:22');

-- ----------------------------
-- Table structure for lt_miniprogram_config
-- ----------------------------
DROP TABLE IF EXISTS `lt_miniprogram_config`;
CREATE TABLE `lt_miniprogram_config`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL,
  `app_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `app_secret` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `description` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `status` tinyint(4) NULL DEFAULT 1,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` bigint(20) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_miniprogram_config_app_id`(`app_id`) USING BTREE,
  INDEX `idx_lt_miniprogram_config_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_miniprogram_config_status`(`status`) USING BTREE,
  INDEX `idx_lt_miniprogram_config_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_miniprogram_config
-- ----------------------------
INSERT INTO `lt_miniprogram_config` VALUES (1, 1, 'wx9c1022529163f994', '163aa1e5f379299b77112caac0d53dc8', '蓝豚智聘', '蓝豚智聘', 1, '2025-11-27 15:36:42', '2025-11-27 15:36:42', NULL);

-- ----------------------------
-- Table structure for lt_occupation
-- ----------------------------
DROP TABLE IF EXISTS `lt_occupation`;
CREATE TABLE `lt_occupation`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL,
  `client_id` bigint(20) NOT NULL,
  `client_name` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `name` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `type` tinyint(4) NULL DEFAULT 1,
  `org_id` bigint(20) NULL DEFAULT NULL,
  `creator_id` bigint(20) NOT NULL,
  `province` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `city` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `area` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `address` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `contact` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `contact_phone` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `salary_type` tinyint(4) NULL DEFAULT 3,
  `min_salary` bigint(20) NULL DEFAULT 0,
  `max_salary` bigint(20) NULL DEFAULT 0,
  `salary_explain` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `salary_day` bigint(20) NULL DEFAULT 0,
  `salary_send_explain` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `job_benefits` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `other_welfare` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `work_hour_explain` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `work_environment` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `food_explain` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `dorm_explain` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `traffic_explain` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `contract_explain` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `insurance_explain` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `min_age` bigint(20) NULL DEFAULT 0,
  `max_age` bigint(20) NULL DEFAULT 0,
  `education` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `work_life` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `sex` tinyint(4) NULL DEFAULT 0,
  `skill` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `category` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `content` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `photo` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `tag` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `industry_id` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `status` tinyint(4) NULL DEFAULT 1,
  `is_down` tinyint(4) NULL DEFAULT 1,
  `is_roof` tinyint(4) NULL DEFAULT 0,
  `remark` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `by_time` datetime(3) NULL DEFAULT NULL,
  `state` tinyint(4) NULL DEFAULT 0,
  `hot` tinyint(4) NULL DEFAULT 0,
  `entry_num` bigint(20) NULL DEFAULT 0,
  `not_role` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  `scene_address` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `scene_text` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_lt_occupation_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_occupation_client_id`(`client_id`) USING BTREE,
  INDEX `idx_lt_occupation_org_id`(`org_id`) USING BTREE,
  INDEX `idx_lt_occupation_creator_id`(`creator_id`) USING BTREE,
  INDEX `idx_lt_occupation_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 7 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_occupation
-- ----------------------------
INSERT INTO `lt_occupation` VALUES (1, 1, 1, '', 'Java开发工程师', 1, 0, 1, '广东省', '深圳市', '南山区', '深南大道10000号腾讯大厦', '李经理', '13800138001', 3, 1500000, 2500000, '月薪15-25K，根据能力定薪', 25, '每月25号发放', '五险一金,带薪年假,节日福利,定期体检', '下午茶、员工旅游', '早9:30-晚6:30，弹性工作制', '现代化办公环境，设施齐全', '提供免费午餐、晚餐', '不提供住宿，提供住房补贴', '地铁直达，交通便利', '签订正式劳动合同', '缴纳五险一金', 22, 35, '本科', '3年以上', 0, 'Java,Spring Boot,MySQL,Redis', '技术,后端开发', '岗位职责：\n1. 负责公司核心业务系统的开发和维护\n2. 参与系统架构设计和技术方案评审\n3. 编写高质量、可维护的代码\n\n任职要求：\n1. 3年以上Java开发经验\n2. 熟悉Spring Boot、MyBatis等框架\n3. 熟悉MySQL、Redis等数据库\n4. 良好的团队协作能力', '', '急聘,五险一金,包吃', '1', 2, 1, 0, '', '2025-12-31 08:00:00.000', 0, 1, 0, '', '2025-10-30 10:35:16', '2025-11-28 14:45:41', '2025-11-28 13:42:35', NULL, NULL);
INSERT INTO `lt_occupation` VALUES (2, 1, 1, '', '前端开发工程师', 1, 0, 1, '广东省', '深圳市', '南山区', '深南大道10000号腾讯大厦', '李经理', '13800138001', 3, 1200000, 2200000, '月薪12-22K，根据能力定薪', 25, '每月25号发放', '五险一金,带薪年假,节日福利,定期体检', '下午茶、员工旅游', '早9:30-晚6:30，弹性工作制', '现代化办公环境，设施齐全', '提供免费午餐、晚餐', '不提供住宿，提供住房补贴', '地铁直达，交通便利', '签订正式劳动合同', '缴纳五险一金', 22, 35, '本科', '2年以上', 0, 'Vue.js,React,TypeScript,HTML5,CSS3', '技术,前端开发', '岗位职责：\n1. 负责Web前端开发工作\n2. 与产品、设计团队协作，实现产品功能\n3. 优化前端性能，提升用户体验\n\n任职要求：\n1. 2年以上前端开发经验\n2. 熟练掌握Vue或React框架\n3. 熟悉HTML5、CSS3、JavaScript', '', '急聘,五险一金,包吃', '1', 2, 1, 0, '', '2025-11-30 08:00:00.000', 0, 1, 0, '', '2025-10-30 10:44:19', '2025-11-28 14:45:41', '2025-11-28 13:42:35', NULL, NULL);
INSERT INTO `lt_occupation` VALUES (3, 1, 1, '', 'Python后端开发', 1, 0, 1, '广东省', '深圳市', '南山区', '深南大道10000号腾讯大厦B栋', '王主管', '13800138002', 3, 1800000, 3000000, '月薪18-30K，年底双薪', 25, '每月25号发放，年底双薪', '五险一金,带薪年假,节日福利,定期体检,股票期权', '下午茶、健身房、员工旅游', '早10:00-晚7:00，双休', '现代化办公环境，人体工学椅', '提供免费三餐及夜宵', '提供员工宿舍或住房补贴2000元/月', '地铁直达，提供班车接送', '签订正式劳动合同', '缴纳五险一金', 23, 40, '本科', '3年以上', 0, 'Python,Django,Flask,PostgreSQL,Docker', '技术,后端开发', '岗位职责：\n1. 负责后端服务开发和维护\n2. 参与系统架构设计\n3. 性能优化和问题排查\n\n任职要求：\n1. 3年以上Python开发经验\n2. 熟悉Django或Flask框架\n3. 熟悉数据库设计和优化', '', '高薪,股票期权,双休', '1', 2, 1, 0, '', '2025-12-15 08:00:00.000', 0, 1, 0, '', '2025-10-30 10:45:38', '2025-11-28 14:45:41', '2025-11-28 13:42:35', NULL, NULL);
INSERT INTO `lt_occupation` VALUES (4, 1, 1, '', '软件测试工程师', 1, 0, 1, '广东省', '深圳市', '南山区', '深南大道10000号腾讯大厦C栋', '张组长', '13800138003', 3, 1000000, 1800000, '月薪10-18K，绩效奖金', 25, '每月25号发放', '五险一金,带薪年假,节日福利', '下午茶、团建活动', '早9:00-晚6:00，大小周', '舒适的办公环境', '提供午餐补贴', '不提供住宿，住房补贴1500元/月', '交通便利，近地铁站', '签订正式劳动合同', '缴纳五险一金', 22, 35, '大专', '1年以上', 0, '软件测试,自动化测试,接口测试', '技术,测试', '岗位职责：\n1. 负责产品功能测试\n2. 编写测试用例和测试报告\n3. 协助开发定位和解决问题\n\n任职要求：\n1. 1年以上测试经验\n2. 熟悉测试理论和方法\n3. 有自动化测试经验者优先', '', '五险一金,双休', '1', 2, 1, 0, '', '2025-11-15 08:00:00.000', 0, 0, 0, '', '2025-10-30 10:46:32', '2025-11-28 14:09:24', '2025-11-28 13:42:35', NULL, NULL);
INSERT INTO `lt_occupation` VALUES (5, 1, 1, '', '产品经理', 1, 0, 1, '广东省', '深圳市', '福田区', '福田中心区益田路5033号平安金融中心', '陈总监', '13800138004', 3, 2000000, 3500000, '月薪20-35K，季度奖金', 10, '每月10号发放，季度奖金', '五险一金,带薪年假,节日福利,定期体检,商业保险', '年度旅游、生日礼金、团建活动', '早9:30-晚6:30，弹性工作', '高端写字楼，视野开阔', '提供餐补，楼下有食堂', '住房补贴3000元/月', '地铁直达，提供停车位', '签订正式劳动合同', '缴纳五险一金及商业保险', 25, 40, '本科', '3年以上', 0, '产品设计,需求分析,原型设计,Axure,数据分析', '产品,产品经理', '岗位职责：\n1. 负责产品规划和需求分析\n2. 撰写产品需求文档\n3. 协调各部门推进产品开发\n4. 跟踪产品数据，持续优化\n\n任职要求：\n1. 3年以上产品经理经验\n2. 优秀的需求分析和沟通能力\n3. 熟练使用Axure等原型工具', '', '高薪,弹性工作,发展空间大', '1', 2, 0, 0, '', '2025-12-20 08:00:00.000', 0, 0, 0, '', '2025-10-30 10:46:50', '2025-11-28 14:09:24', '2025-11-28 13:42:35', NULL, NULL);
INSERT INTO `lt_occupation` VALUES (6, 1, 1, '', 'UI设计师', 2, 0, 1, '广东省', '深圳市', '南山区', '科技园南区深南大道9988号', '刘主管', '13800138005', 2, 30000, 50000, '日薪300-500元，按天结算', 15, '每月15号结算上月工资', '包吃,交通补贴', '下午茶', '早9:00-晚6:00，做五休二', '创意工作室环境', '提供免费午餐', '不提供住宿', '交通补贴20元/天', '签订劳务合同', '购买雇主责任险', 20, 35, '大专', '1年以上', 0, 'Photoshop,Sketch,Figma,UI设计,交互设计', '设计,UI设计', '岗位职责：\n1. 负责产品界面设计\n2. 制作设计规范和组件库\n3. 与产品、开发沟通需求\n\n任职要求：\n1. 1年以上UI设计经验\n2. 熟练使用PS、Sketch等设计工具\n3. 有作品集展示', '', '包吃,环境好,临时工', '1', 2, 0, 0, '', '2025-11-10 08:00:00.000', 0, 0, 0, '', '2025-10-30 10:46:57', '2025-11-28 14:09:24', '2025-11-28 13:42:35', NULL, NULL);

-- ----------------------------
-- Table structure for lt_occupation_collect
-- ----------------------------
DROP TABLE IF EXISTS `lt_occupation_collect`;
CREATE TABLE `lt_occupation_collect`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `user_id` bigint(20) NOT NULL,
  `occupation_id` bigint(20) NOT NULL,
  `merchant_id` bigint(20) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_user_occupation`(`user_id`, `occupation_id`, `deleted_at`) USING BTREE,
  INDEX `idx_lt_occupation_collect_occupation_id`(`occupation_id`) USING BTREE,
  INDEX `idx_lt_occupation_collect_merchant_id`(`merchant_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_occupation_collect
-- ----------------------------

-- ----------------------------
-- Table structure for lt_office_staff_rightbot
-- ----------------------------
DROP TABLE IF EXISTS `lt_office_staff_rightbot`;
CREATE TABLE `lt_office_staff_rightbot`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  `manage_id` bigint(20) NOT NULL,
  `office_staff_id` bigint(20) NOT NULL,
  `rightbot_staff_id` bigint(20) NOT NULL,
  `bind_time` datetime(3) NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_merchant_staff`(`rightbot_staff_id`) USING BTREE,
  INDEX `idx_lt_office_staff_rightbot_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_office_staff_rightbot_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_office_staff_rightbot_manage_id`(`manage_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_office_staff_rightbot
-- ----------------------------

-- ----------------------------
-- Table structure for lt_permission
-- ----------------------------
DROP TABLE IF EXISTS `lt_permission`;
CREATE TABLE `lt_permission`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `parent_id` bigint(20) NULL DEFAULT 0,
  `name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `code` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `type` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `path` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `component` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `icon` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `api_path` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `api_method` varchar(10) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `is_visible` tinyint(4) NULL DEFAULT 1,
  `is_cache` tinyint(4) NULL DEFAULT 1,
  `sort` bigint(20) NULL DEFAULT 0,
  `status` tinyint(4) NULL DEFAULT 1,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_permission_code`(`code`) USING BTREE,
  INDEX `idx_lt_permission_parent_id`(`parent_id`) USING BTREE,
  INDEX `idx_lt_permission_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_permission_merchant_id`(`merchant_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 277 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_permission
-- ----------------------------
INSERT INTO `lt_permission` VALUES (1, 0, '系统管理', 'system', 'menu', '/system', 'Layout', 'SettingOutlined', NULL, NULL, 1, 1, 1, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (2, 0, '业务管理', 'business', 'menu', '/business', 'Layout', 'ShoppingOutlined', NULL, NULL, 1, 1, 2, 1, '2025-10-29 16:52:56', '2025-10-29 17:02:44', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (11, 1, '用户管理', 'system:user', 'menu', '/system/users', 'System/User', 'UserOutlined', NULL, NULL, 1, 1, 1, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (12, 1, '角色管理', 'system:role', 'menu', '/system/roles', 'System/Role', 'TeamOutlined', NULL, NULL, 1, 1, 2, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (13, 1, '权限管理', 'system:permission', 'menu', '/system/permissions', 'System/Permission', 'SafetyOutlined', NULL, NULL, 1, 1, 3, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (14, 1, '部门管理', 'system:dept', 'menu', '/system/depts', 'System/Dept', 'ApartmentOutlined', NULL, NULL, 1, 1, 4, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (16, 1, '企业微信配置', 'system:wework', 'menu', '/system/wework-config', 'System/WeworkConfig', 'WechatOutlined', NULL, NULL, 1, 1, 6, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (17, 1, '标签管理', 'system:label', 'menu', '/system/label', 'System/Label', 'TagsOutlined', NULL, NULL, 1, 1, 7, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (21, 2, '职位管理', 'business:occupation', 'menu', '/business/occupation', 'Business/Occupation', 'FileTextOutlined', NULL, NULL, 1, 1, 2, 1, '2025-10-29 16:52:56', '2025-10-29 17:02:44', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (111, 11, '用户查询', 'system:user:list', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 1, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (112, 11, '用户新增', 'system:user:create', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 2, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (113, 11, '用户编辑', 'system:user:update', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 3, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (114, 11, '用户删除', 'system:user:delete', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 4, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (121, 12, '角色查询', 'system:role:list', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 1, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (122, 12, '角色新增', 'system:role:create', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 2, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (123, 12, '角色编辑', 'system:role:update', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 3, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (124, 12, '角色删除', 'system:role:delete', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 4, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (125, 12, '分配权限', 'system:role:assign', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 5, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (131, 13, '权限查询', 'system:permission:list', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 1, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (132, 13, '权限新增', 'system:permission:create', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 2, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (133, 13, '权限编辑', 'system:permission:update', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 3, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (134, 13, '权限删除', 'system:permission:delete', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 4, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (141, 14, '部门查询', 'system:dept:list', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 1, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (142, 14, '部门新增', 'system:dept:create', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 2, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (143, 14, '部门编辑', 'system:dept:update', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 3, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (144, 14, '部门删除', 'system:dept:delete', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 4, 1, '2025-10-29 15:45:50', '2025-10-29 15:45:50', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (161, 16, '查看配置', 'system:wework:view', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 1, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (162, 16, '保存配置', 'system:wework:save', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 2, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (163, 16, '测试连接', 'system:wework:test', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 3, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (171, 17, '查看标签', 'system:label:list', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 1, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (172, 17, '新增标签', 'system:label:create', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 2, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (173, 17, '编辑标签', 'system:label:update', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 3, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (174, 17, '删除标签', 'system:label:delete', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 4, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (175, 17, '同步标签', 'system:label:sync', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 5, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (176, 17, '类型管理', 'system:label:type', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 6, 1, '2025-10-30 12:00:43', '2025-10-30 12:00:43', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (211, 21, '职位查询', 'business:occupation:list', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 1, 1, '2025-10-29 16:52:56', '2025-10-29 16:57:14', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (212, 21, '职位新增', 'business:occupation:create', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 2, 1, '2025-10-29 16:52:56', '2025-10-29 16:57:14', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (213, 21, '职位编辑', 'business:occupation:update', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 3, 1, '2025-10-29 16:52:56', '2025-10-29 16:57:14', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (214, 21, '职位删除', 'business:occupation:delete', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 4, 1, '2025-10-29 16:52:56', '2025-10-29 16:57:14', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (215, 21, '职位详情', 'business:occupation:detail', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 5, 1, '2025-10-29 16:52:56', '2025-10-29 16:57:14', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (216, 21, '上下架管理', 'business:occupation:status', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 6, 1, '2025-10-29 16:52:56', '2025-10-29 16:57:14', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (217, 21, '职位审核', 'business:occupation:audit', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 7, 1, '2025-10-29 16:52:56', '2025-10-29 16:57:14', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (225, 2, '项目管理', 'business:client', 'menu', '/business/client', 'pages/Business/Client/index.tsx', 'ProjectOutlined', NULL, NULL, 1, 1, 1, 1, '2025-10-30 09:25:23', '2025-10-30 09:25:23', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (226, 225, '项目列表', 'business:client:list', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 1, 1, '2025-10-30 09:25:23', '2025-10-30 09:25:23', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (227, 225, '新增项目', 'business:client:create', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 2, 1, '2025-10-30 09:25:23', '2025-10-30 09:25:23', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (228, 225, '编辑项目', 'business:client:update', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 3, 1, '2025-10-30 09:25:23', '2025-10-30 09:25:23', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (229, 225, '删除项目', 'business:client:delete', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 4, 1, '2025-10-30 09:25:23', '2025-10-30 09:25:23', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (230, 225, '项目详情', 'business:client:detail', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 5, 1, '2025-10-30 09:25:23', '2025-10-30 09:25:23', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (231, 225, '更新状态', 'business:client:state', 'button', NULL, NULL, NULL, NULL, NULL, 1, 1, 6, 1, '2025-10-30 09:25:23', '2025-10-30 09:25:23', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (249, 1, 'RightBot配置', 'system:rightbot', 'menu', '/system/rightbot-config', NULL, 'RobotOutlined', NULL, NULL, 1, 1, 80, 1, '2025-10-31 09:34:57', '2025-10-31 09:34:57', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (250, 249, '查看配置', 'system:rightbot:view', 'button', '', NULL, '', NULL, NULL, 1, 1, 1, 1, '2025-10-31 09:34:57', '2025-10-31 09:34:57', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (251, 249, '保存配置', 'system:rightbot:save', 'button', '', NULL, '', NULL, NULL, 1, 1, 2, 1, '2025-10-31 09:34:57', '2025-10-31 09:34:57', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (252, 249, '测试连接', 'system:rightbot:test', 'button', '', NULL, '', NULL, NULL, 1, 1, 3, 1, '2025-10-31 09:34:57', '2025-10-31 09:34:57', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (253, 0, 'AI员工管理', 'staff', 'menu', '/staff', NULL, 'TeamOutlined', NULL, NULL, 1, 1, 3, 1, '2025-10-31 09:34:57', '2025-10-31 09:34:57', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (254, 253, '员工列表', 'staff:list', 'menu', '/staff/list', NULL, 'UnorderedListOutlined', NULL, NULL, 1, 1, 1, 1, '2025-10-31 09:34:57', '2025-10-31 09:34:57', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (255, 254, '同步员工', 'staff:list:sync', 'button', '', NULL, '', NULL, NULL, 1, 1, 1, 1, '2025-10-31 09:34:57', '2025-10-31 09:34:57', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (256, 254, '查看列表', 'staff:list:view', 'button', '', NULL, '', NULL, NULL, 1, 1, 2, 1, '2025-10-31 09:34:57', '2025-10-31 09:34:57', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (257, 254, '绑定员工', 'staff:list:bind', 'button', '', NULL, '', NULL, NULL, 1, 1, 3, 1, '2025-10-31 09:34:57', '2025-10-31 09:34:57', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (258, 254, '解除绑定', 'staff:list:unbind', 'button', '', NULL, '', NULL, NULL, 1, 1, 4, 1, '2025-10-31 09:34:57', '2025-10-31 09:34:57', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (259, 253, 'AI知识库管理', 'staff:knowledge', 'menu', '/staff/knowledge', NULL, 'BookOutlined', NULL, NULL, 1, 1, 2, 1, '2025-10-31 09:51:46', '2025-10-31 09:51:46', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (260, 259, '同步知识库', 'staff:knowledge:sync', 'button', '', NULL, '', NULL, NULL, 1, 1, 1, 1, '2025-10-31 09:51:46', '2025-10-31 09:51:46', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (261, 259, '知识库列表', 'staff:knowledge:list', 'button', '', NULL, '', NULL, NULL, 1, 1, 2, 1, '2025-10-31 09:51:46', '2025-10-31 09:51:46', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (262, 259, '查看详情', 'staff:knowledge:detail', 'button', '', NULL, '', NULL, NULL, 1, 1, 3, 1, '2025-10-31 09:51:46', '2025-10-31 09:51:46', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (263, 259, '更新状态', 'staff:knowledge:status', 'button', '', NULL, '', NULL, NULL, 1, 1, 4, 1, '2025-10-31 09:51:46', '2025-10-31 09:51:46', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (264, 259, '绑定员工', 'staff:knowledge:bind', 'button', '', NULL, '', NULL, NULL, 1, 1, 5, 1, '2025-10-31 09:51:46', '2025-10-31 09:51:46', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (265, 259, '解绑员工', 'staff:knowledge:unbind', 'button', '', NULL, '', NULL, NULL, 1, 1, 6, 1, '2025-10-31 09:51:46', '2025-10-31 09:51:46', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (266, 1, '小程序配置', 'system:miniprogram', 'menu', '/system/mini-program', NULL, 'MobileOutlined', NULL, NULL, 1, 1, 40, 1, '2025-10-31 17:45:22', '2025-10-31 17:45:22', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (267, 266, '查看配置', 'system:miniprogram:view', 'button', '', NULL, '', NULL, NULL, 1, 1, 1, 1, '2025-10-31 17:45:22', '2025-10-31 17:45:22', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (268, 266, '保存配置', 'system:miniprogram:save', 'button', '', NULL, '', NULL, NULL, 1, 1, 2, 1, '2025-10-31 17:45:22', '2025-10-31 17:45:22', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (269, 266, '测试配置', 'system:miniprogram:test', 'button', '', NULL, '', NULL, NULL, 1, 1, 3, 1, '2025-10-31 17:45:22', '2025-10-31 17:45:22', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (270, 266, '平台配置', 'system:miniprogram:platform', 'button', '', NULL, '', NULL, NULL, 1, 1, 4, 1, '2025-10-31 17:45:22', '2025-10-31 17:45:22', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (272, 2, '入职管理', 'business:induction', 'menu', '/business/induction', 'Business/Induction', 'TeamOutlined', NULL, NULL, 1, 1, 10, 1, '2025-11-25 17:25:24', '2025-11-25 17:25:24', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (273, 272, '查看列表', 'business:induction:list', 'button', '', '', '', NULL, NULL, 1, 1, 1, 1, '2025-11-25 17:25:24', '2025-11-25 17:25:24', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (274, 272, '查看详情', 'business:induction:detail', 'button', '', '', '', NULL, NULL, 1, 1, 2, 1, '2025-11-25 17:25:24', '2025-11-25 17:25:24', '2025-11-28 13:42:33', 1);
INSERT INTO `lt_permission` VALUES (275, 272, '审核', 'business:induction:audit', 'button', '', '', '', NULL, NULL, 1, 1, 3, 1, '2025-11-25 17:25:24', '2025-11-25 17:25:24', '2025-11-28 13:42:33', 1);

-- ----------------------------
-- Table structure for lt_position
-- ----------------------------
DROP TABLE IF EXISTS `lt_position`;
CREATE TABLE `lt_position`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `code` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `level` bigint(20) NULL DEFAULT NULL,
  `sort` bigint(20) NULL DEFAULT 0,
  `status` tinyint(4) NULL DEFAULT 1,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_lt_position_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_position
-- ----------------------------

-- ----------------------------
-- Table structure for lt_resume
-- ----------------------------
DROP TABLE IF EXISTS `lt_resume`;
CREATE TABLE `lt_resume`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  `candidate_id` bigint(20) NOT NULL,
  `advantage` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `expect_city` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `expect_position` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `expect_salary` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_resume_candidate_id`(`candidate_id`) USING BTREE,
  INDEX `idx_lt_resume_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_resume_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_resume
-- ----------------------------

-- ----------------------------
-- Table structure for lt_resume_education
-- ----------------------------
DROP TABLE IF EXISTS `lt_resume_education`;
CREATE TABLE `lt_resume_education`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  `resume_id` bigint(20) NOT NULL,
  `school_name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `major` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `degree` tinyint(4) NULL DEFAULT NULL,
  `start_time` datetime(3) NULL DEFAULT NULL,
  `end_time` datetime(3) NULL DEFAULT NULL,
  `description` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_lt_resume_education_resume_id`(`resume_id`) USING BTREE,
  INDEX `idx_lt_resume_education_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_resume_education_merchant_id`(`merchant_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_resume_education
-- ----------------------------

-- ----------------------------
-- Table structure for lt_resume_work
-- ----------------------------
DROP TABLE IF EXISTS `lt_resume_work`;
CREATE TABLE `lt_resume_work`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  `resume_id` bigint(20) NOT NULL,
  `company_name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `position` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `start_time` datetime(3) NULL DEFAULT NULL,
  `end_time` datetime(3) NULL DEFAULT NULL,
  `description` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_lt_resume_work_resume_id`(`resume_id`) USING BTREE,
  INDEX `idx_lt_resume_work_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_resume_work_merchant_id`(`merchant_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_resume_work
-- ----------------------------

-- ----------------------------
-- Table structure for lt_rightbot_config
-- ----------------------------
DROP TABLE IF EXISTS `lt_rightbot_config`;
CREATE TABLE `lt_rightbot_config`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  `app_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `secret` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `tenant_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `api_url` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT 'http://scrm-test.rightbot.cn:8888',
  `status` tinyint(4) NULL DEFAULT 1,
  `remark` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_rightbot_config_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_rightbot_config_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_rightbot_config
-- ----------------------------

-- ----------------------------
-- Table structure for lt_rightbot_occupation
-- ----------------------------
DROP TABLE IF EXISTS `lt_rightbot_occupation`;
CREATE TABLE `lt_rightbot_occupation`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  `occupation_id` bigint(20) NOT NULL,
  `staff_id` bigint(20) NOT NULL,
  `manage_id` bigint(20) NOT NULL,
  `link` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `sync_status` tinyint(4) NULL DEFAULT 1,
  `knowledge_id` bigint(20) NULL DEFAULT NULL,
  `ai_knowledge_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `knowledge_doc_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `knowledge_doc_paragraph_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `push_time` datetime(3) NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_merchant_occ_staff`(`occupation_id`, `staff_id`) USING BTREE,
  INDEX `idx_lt_rightbot_occupation_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_rightbot_occupation_staff_id`(`staff_id`) USING BTREE,
  INDEX `idx_lt_rightbot_occupation_manage_id`(`manage_id`) USING BTREE,
  INDEX `idx_lt_rightbot_occupation_sync_status`(`sync_status`) USING BTREE,
  INDEX `idx_lt_rightbot_occupation_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_rightbot_occupation
-- ----------------------------

-- ----------------------------
-- Table structure for lt_rightbot_staff
-- ----------------------------
DROP TABLE IF EXISTS `lt_rightbot_staff`;
CREATE TABLE `lt_rightbot_staff`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  `staff_account_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `nick_name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `wechat_no` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `platform_type` tinyint(4) NULL DEFAULT NULL,
  `knowledge_id` bigint(20) NULL DEFAULT 0,
  `knowledge_path` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `knowledge_doc_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `status` tinyint(4) NULL DEFAULT 1,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_merchant_staff`(`staff_account_id`) USING BTREE,
  INDEX `idx_lt_rightbot_staff_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_rightbot_staff_knowledge_id`(`knowledge_id`) USING BTREE,
  INDEX `idx_lt_rightbot_staff_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_rightbot_staff
-- ----------------------------

-- ----------------------------
-- Table structure for lt_role
-- ----------------------------
DROP TABLE IF EXISTS `lt_role`;
CREATE TABLE `lt_role`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `name` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `code` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `type` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT 'custom',
  `data_scope` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT 'custom',
  `data_scope_depts` text CHARACTER SET utf8 COLLATE utf8_general_ci NULL,
  `sort` bigint(20) NULL DEFAULT 0,
  `status` tinyint(4) NULL DEFAULT 1,
  `remark` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  `merchant_id` bigint(20) NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_role_code`(`code`) USING BTREE,
  INDEX `idx_lt_role_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_role_merchant_id`(`merchant_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_role
-- ----------------------------
INSERT INTO `lt_role` VALUES (1, '超级管理员', 'admin', 'custom', 'all', NULL, 1, 1, '系统超级管理员，拥有所有权限', '2025-10-29 15:45:50', '2025-11-03 08:59:48', '2025-11-28 13:42:32', 1);
INSERT INTO `lt_role` VALUES (2, '', '', 'custom', 'custom', NULL, 0, 0, '', '2025-12-04 10:32:48', '2025-12-04 10:32:48', '2025-12-04 10:32:47', 1);

-- ----------------------------
-- Table structure for lt_role_permission
-- ----------------------------
DROP TABLE IF EXISTS `lt_role_permission`;
CREATE TABLE `lt_role_permission`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `role_id` bigint(20) NOT NULL,
  `permission_id` bigint(20) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_role_permission`(`role_id`, `permission_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 638 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_role_permission
-- ----------------------------
INSERT INTO `lt_role_permission` VALUES (560, 1, 2, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (561, 1, 11, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (562, 1, 12, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (563, 1, 13, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (564, 1, 14, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (565, 1, 16, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (566, 1, 17, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (567, 1, 21, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (568, 1, 111, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (569, 1, 112, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (570, 1, 113, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (571, 1, 114, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (572, 1, 121, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (573, 1, 122, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (574, 1, 123, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (575, 1, 124, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (576, 1, 125, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (577, 1, 131, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (578, 1, 132, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (579, 1, 133, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (580, 1, 134, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (581, 1, 141, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (582, 1, 142, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (583, 1, 143, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (584, 1, 144, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (585, 1, 161, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (586, 1, 162, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (587, 1, 163, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (588, 1, 171, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (589, 1, 172, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (590, 1, 173, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (591, 1, 174, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (592, 1, 175, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (593, 1, 176, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (594, 1, 211, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (595, 1, 212, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (596, 1, 213, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (597, 1, 214, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (598, 1, 215, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (599, 1, 216, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (600, 1, 217, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (601, 1, 225, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (602, 1, 226, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (603, 1, 227, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (604, 1, 228, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (605, 1, 229, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (606, 1, 230, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (607, 1, 231, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (608, 1, 249, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (609, 1, 250, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (610, 1, 251, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (611, 1, 252, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (612, 1, 253, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (613, 1, 254, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (614, 1, 255, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (615, 1, 256, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (616, 1, 257, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (617, 1, 258, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (618, 1, 259, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (619, 1, 260, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (620, 1, 261, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (621, 1, 262, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (622, 1, 263, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (623, 1, 264, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (624, 1, 265, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (625, 1, 266, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (626, 1, 267, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (627, 1, 268, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (628, 1, 269, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (629, 1, 270, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (630, 1, 1, '2025-11-03 08:59:49');
INSERT INTO `lt_role_permission` VALUES (631, 1, 272, '2025-11-25 17:25:24');
INSERT INTO `lt_role_permission` VALUES (632, 1, 275, '2025-11-25 17:25:24');
INSERT INTO `lt_role_permission` VALUES (633, 1, 274, '2025-11-25 17:25:24');
INSERT INTO `lt_role_permission` VALUES (634, 1, 273, '2025-11-25 17:25:24');

-- ----------------------------
-- Table structure for lt_user
-- ----------------------------
DROP TABLE IF EXISTS `lt_user`;
CREATE TABLE `lt_user`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `wechat_id` bigint(20) NOT NULL,
  `merchant_id` bigint(20) NOT NULL,
  `alias` varchar(80) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `mobile` varchar(15) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `id_card` varchar(40) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `password` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `nickname` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `avatar` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `gender` tinyint(4) NULL DEFAULT 0,
  `auth` tinyint(4) NOT NULL DEFAULT 0,
  `level` tinyint(4) NOT NULL DEFAULT 1,
  `status` tinyint(4) NOT NULL DEFAULT 1,
  `disable` tinyint(4) NOT NULL DEFAULT 2,
  `register_ip` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `register_time` datetime(3) NULL DEFAULT NULL,
  `channel` tinyint(4) NOT NULL DEFAULT 0,
  `register_source` tinyint(4) NOT NULL DEFAULT 2,
  `eu` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `customer_account_id` varchar(80) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `id_card_face` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `id_card_back` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `wxwork_user_id` varchar(80) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `staff_account_id` varchar(80) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT '',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_wechat_merchant`(`wechat_id`, `merchant_id`) USING BTREE,
  INDEX `idx_lt_user_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_user_mobile`(`mobile`) USING BTREE,
  INDEX `idx_lt_user_id_card`(`id_card`) USING BTREE,
  INDEX `idx_lt_user_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_user_wechat_id`(`wechat_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 5 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_user
-- ----------------------------
INSERT INTO `lt_user` VALUES (1, 1, 2, '', '', '', '', '多恩诺嘉尔大门保安', 'http://localhost:8080/uploads/images/20251128/5bcbe5ec-2655-4126-8fc1-915c639805a7.jpeg', 0, 0, 1, 1, 2, '', NULL, 0, 2, '', '', '', '', '', '', '2025-11-28 16:00:35', '2025-12-01 09:15:27', NULL);
INSERT INTO `lt_user` VALUES (2, 1, 1, '', '', '', '', '多恩诺嘉尔大门保安', 'http://localhost:8080/uploads/images/20251201/df024e8b-6631-4f9e-b720-6793b1b15a06.jpeg', 0, 0, 1, 1, 2, '', NULL, 0, 2, '', '', '', '', '', '', '2025-11-28 16:00:35', '2025-12-01 09:15:57', NULL);

-- ----------------------------
-- Table structure for lt_user_session
-- ----------------------------
DROP TABLE IF EXISTS `lt_user_session`;
CREATE TABLE `lt_user_session`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `wechat_id` bigint(20) NOT NULL,
  `user_id` bigint(20) NOT NULL,
  `merchant_id` bigint(20) NOT NULL,
  `app_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `token` varchar(255) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `platform` varchar(20) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL DEFAULT 'miniprogram',
  `device_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `device_info` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `ip` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `expires_at` bigint(20) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_user_session_token`(`token`) USING BTREE,
  INDEX `idx_lt_user_session_wechat_id`(`wechat_id`) USING BTREE,
  INDEX `idx_lt_user_session_user_id`(`user_id`) USING BTREE,
  INDEX `idx_lt_user_session_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_user_session_app_id`(`app_id`) USING BTREE,
  INDEX `idx_lt_user_session_expires_at`(`expires_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 19 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_user_session
-- ----------------------------
INSERT INTO `lt_user_session` VALUES (1, 1, 1, 1, 'wx9c1022529163f994', '8d16a2cfc4b7fb9a29e15531e2868f6d', 'miniprogram', '', '', '', 1764921635, '2025-11-28 16:00:35', '2025-11-28 16:00:35');
INSERT INTO `lt_user_session` VALUES (2, 1, 1, 1, 'wx9c1022529163f994', '5b11e65df3aed42bce8895966e70226a', 'miniprogram', '', '', '', 1764925410, '2025-11-28 17:03:30', '2025-11-28 17:03:30');
INSERT INTO `lt_user_session` VALUES (3, 1, 1, 1, 'wx9c1022529163f994', '00d99d99e07f7449ee55f0a4b5314d0e', 'miniprogram', '', '', '', 1764926997, '2025-11-28 17:29:57', '2025-11-28 17:29:57');
INSERT INTO `lt_user_session` VALUES (4, 1, 1, 1, 'wx9c1022529163f994', '3887bc477455793b34322214e4e0b56a', 'miniprogram', '', '', '', 1764927588, '2025-11-28 17:39:49', '2025-11-28 17:39:49');
INSERT INTO `lt_user_session` VALUES (5, 1, 2, 1, 'wx9c1022529163f994', 'b97567ebdb3459bd88f66fbca1edd424', 'miniprogram', '', '', '', 1764928107, '2025-11-28 17:48:28', '2025-11-28 17:48:28');
INSERT INTO `lt_user_session` VALUES (6, 1, 2, 1, 'wx9c1022529163f994', '9f0dd2aef016c2dcbb632022d7c70285', 'miniprogram', '', '', '', 1764928447, '2025-11-28 17:54:07', '2025-11-28 17:54:07');
INSERT INTO `lt_user_session` VALUES (7, 1, 2, 1, 'wx9c1022529163f994', '4798c828cd11e05a5ff16d95085da673', 'miniprogram', '', '', '', 1764928857, '2025-11-28 18:00:58', '2025-11-28 18:00:58');
INSERT INTO `lt_user_session` VALUES (8, 1, 2, 1, 'wx9c1022529163f994', 'd15b06e6b5521942afc2b297223c347e', 'miniprogram', '', '', '', 1764928994, '2025-11-28 18:03:15', '2025-11-28 18:03:15');
INSERT INTO `lt_user_session` VALUES (9, 1, 2, 1, 'wx9c1022529163f994', '8dec6ab820d5020100009c2ae306c04f', 'miniprogram', '', '', '', 1764929558, '2025-11-28 18:12:39', '2025-11-28 18:12:39');
INSERT INTO `lt_user_session` VALUES (10, 1, 2, 1, 'wx9c1022529163f994', 'e3aa6e174f8d4d1da4f08c4a9592b8ce', 'miniprogram', '', '', '', 1764929632, '2025-11-28 18:13:52', '2025-11-28 18:13:52');
INSERT INTO `lt_user_session` VALUES (11, 1, 2, 1, 'wx9c1022529163f994', 'b53926376497b7f49a89513629c4c0fc', 'miniprogram', '', '', '', 1764929841, '2025-11-28 18:17:21', '2025-11-28 18:17:21');
INSERT INTO `lt_user_session` VALUES (12, 1, 2, 1, 'wx9c1022529163f994', '607194a2cfcc879116bfe5ba9b614296', 'miniprogram', '', '', '', 1764929978, '2025-11-28 18:19:39', '2025-11-28 18:19:39');
INSERT INTO `lt_user_session` VALUES (13, 1, 2, 1, 'wx9c1022529163f994', 'ea1fd159118e36ea88095837340a56bc', 'miniprogram', '', '', '', 1765153188, '2025-12-01 08:19:49', '2025-12-01 08:19:49');
INSERT INTO `lt_user_session` VALUES (14, 1, 1, 1, 'wx9c1022529163f994', '7720a7d4338274794eeac3bf91ae78ef', 'miniprogram', '', '', '', 1765153395, '2025-12-01 08:23:15', '2025-12-01 08:23:15');
INSERT INTO `lt_user_session` VALUES (15, 1, 2, 1, 'wx9c1022529163f994', 'fedc36bdd7416ea3315782e2661206c9', 'miniprogram', '', '', '', 1765156547, '2025-12-01 09:15:47', '2025-12-01 09:15:47');
INSERT INTO `lt_user_session` VALUES (16, 1, 2, 1, 'wx9c1022529163f994', 'bca70658ffd5c201fade26e5a5ffab59', 'miniprogram', '', '', '', 1765156574, '2025-12-01 09:16:14', '2025-12-01 09:16:14');
INSERT INTO `lt_user_session` VALUES (17, 1, 2, 1, 'wx9c1022529163f994', '28c1c12f6f2c14626be279edca90e334', 'miniprogram', '', '', '', 1765158870, '2025-12-01 09:54:30', '2025-12-01 09:54:30');
INSERT INTO `lt_user_session` VALUES (18, 1, 2, 1, 'wx9c1022529163f994', '0bc5f831a5f57a676991868db640e3cfad45767359c70aafb2bca8397d82c05a', 'miniprogram', '', '', '', 1765160220, '2025-12-01 10:17:00', '2025-12-01 10:17:00');

-- ----------------------------
-- Table structure for lt_wechat_merchant
-- ----------------------------
DROP TABLE IF EXISTS `lt_wechat_merchant`;
CREATE TABLE `lt_wechat_merchant`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `wechat_id` bigint(20) NOT NULL,
  `merchant_id` bigint(20) NOT NULL,
  `app_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `openid` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `session_key` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `subscribe` tinyint(4) NULL DEFAULT 0,
  `subscribe_time` datetime(3) NULL DEFAULT NULL,
  `last_login_time` datetime(3) NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_wechat_merchant_open_id`(`openid`) USING BTREE,
  UNIQUE INDEX `idx_wechat_merchant`(`wechat_id`, `merchant_id`) USING BTREE,
  INDEX `idx_lt_wechat_merchant_app_id`(`app_id`) USING BTREE,
  INDEX `idx_lt_wechat_merchant_deleted_at`(`deleted_at`) USING BTREE,
  INDEX `idx_lt_wechat_merchant_wechat_id`(`wechat_id`) USING BTREE,
  INDEX `idx_lt_wechat_merchant_merchant_id`(`merchant_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_wechat_merchant
-- ----------------------------
INSERT INTO `lt_wechat_merchant` VALUES (1, 1, 1, 'wx9c1022529163f994', 'oaz1P18fVqOOr4IOk6Xrrj-WGTWE', '8sBChXZDwppyfxP22G6xaQ==', 0, NULL, '2025-12-01 10:17:00.289', '2025-11-28 16:00:35', '2025-12-01 10:17:00', NULL);

-- ----------------------------
-- Table structure for lt_wechat_user
-- ----------------------------
DROP TABLE IF EXISTS `lt_wechat_user`;
CREATE TABLE `lt_wechat_user`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `unionid` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `nickname` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `avatar` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `gender` tinyint(4) NULL DEFAULT 0,
  `country` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `province` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `city` varchar(50) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_wechat_user_union_id`(`unionid`) USING BTREE,
  INDEX `idx_lt_wechat_user_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_wechat_user
-- ----------------------------
INSERT INTO `lt_wechat_user` VALUES (1, 'o82050ozUjESnTgRz2L89fDVHCbw', '微信用户', 'https://thirdwx.qlogo.cn/mmopen/vi_32/POgEwh4mIHO4nibH0KlMECNjjGxQUq24ZEaGT4poC6icRiccVGKSyXwibcPq4BWmiaIGuG1icwxaQX6grC9VemZoJ8rg/132', 0, '', '', '', '2025-11-28 16:00:35', '2025-11-28 16:42:25', NULL);

-- ----------------------------
-- Table structure for lt_wework_config
-- ----------------------------
DROP TABLE IF EXISTS `lt_wework_config`;
CREATE TABLE `lt_wework_config`  (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `merchant_id` bigint(20) NOT NULL,
  `corp_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `secret` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NOT NULL,
  `agent_id` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `token` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `aes_key` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `status` tinyint(4) NULL DEFAULT 1,
  `remark` varchar(500) CHARACTER SET utf8 COLLATE utf8_general_ci NULL DEFAULT NULL,
  `last_sync_at` datetime(3) NULL DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_lt_wework_config_merchant_id`(`merchant_id`) USING BTREE,
  INDEX `idx_lt_wework_config_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = Compact;

-- ----------------------------
-- Records of lt_wework_config
-- ----------------------------

SET FOREIGN_KEY_CHECKS = 1;
