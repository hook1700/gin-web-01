-- ============================================================
-- gin-web-01 初始化 SQL
-- 字符集：utf8mb4
-- ============================================================

CREATE DATABASE IF NOT EXISTS `gin_web_01`
    DEFAULT CHARACTER SET utf8mb4
    DEFAULT COLLATE utf8mb4_unicode_ci;

USE `gin_web_01`;

-- ============================================================
-- 用户表
-- ============================================================
DROP TABLE IF EXISTS `t_user`;
CREATE TABLE `t_user` (
    `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `username`   VARCHAR(50)     NOT NULL                COMMENT '用户名',
    `password`   VARCHAR(255)    NOT NULL                COMMENT '密码(bcrypt)',
    `nickname`   VARCHAR(50)     DEFAULT ''              COMMENT '昵称',
    `email`      VARCHAR(100)    DEFAULT ''              COMMENT '邮箱',
    `phone`      VARCHAR(20)     DEFAULT ''              COMMENT '手机号',
    `avatar`     VARCHAR(255)    DEFAULT ''              COMMENT '头像URL',
    `status`     TINYINT         NOT NULL DEFAULT 1      COMMENT '1-正常 0-禁用',
    `created_at` DATETIME        NOT NULL                COMMENT '创建时间',
    `updated_at` DATETIME        NOT NULL                COMMENT '更新时间',
    `deleted_at` DATETIME        DEFAULT NULL            COMMENT '软删除时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_username` (`username`),
    KEY `idx_email` (`email`),
    KEY `idx_phone` (`phone`),
    KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- ============================================================
-- 商品表
-- ============================================================
DROP TABLE IF EXISTS `t_product`;
CREATE TABLE `t_product` (
    `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `name`        VARCHAR(100)    NOT NULL                COMMENT '商品名称',
    `description` VARCHAR(500)    DEFAULT ''              COMMENT '商品描述',
    `price`       DECIMAL(10,2)   NOT NULL DEFAULT 0.00   COMMENT '单价',
    `stock`       INT             NOT NULL DEFAULT 0      COMMENT '库存',
    `category`    VARCHAR(50)     DEFAULT ''              COMMENT '分类',
    `image`       VARCHAR(255)    DEFAULT ''              COMMENT '主图URL',
    `status`      TINYINT         NOT NULL DEFAULT 1      COMMENT '1-上架 0-下架',
    `created_at`  DATETIME        NOT NULL                COMMENT '创建时间',
    `updated_at`  DATETIME        NOT NULL                COMMENT '更新时间',
    `deleted_at`  DATETIME        DEFAULT NULL            COMMENT '软删除时间',
    PRIMARY KEY (`id`),
    KEY `idx_name` (`name`),
    KEY `idx_category` (`category`),
    KEY `idx_status` (`status`),
    KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品表';

-- ============================================================
-- 订单表
-- ============================================================
DROP TABLE IF EXISTS `t_order`;
CREATE TABLE `t_order` (
    `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `order_no`     VARCHAR(32)     NOT NULL                COMMENT '订单号',
    `user_id`      BIGINT UNSIGNED NOT NULL                COMMENT '用户ID',
    `total_amount` DECIMAL(12,2)   NOT NULL DEFAULT 0.00   COMMENT '订单总额',
    `status`       TINYINT         NOT NULL DEFAULT 1      COMMENT '1-待支付 2-已支付 3-已发货 4-已完成 5-已取消',
    `remark`       VARCHAR(255)    DEFAULT ''              COMMENT '备注',
    `paid_at`      DATETIME        DEFAULT NULL            COMMENT '支付时间',
    `created_at`   DATETIME        NOT NULL                COMMENT '创建时间',
    `updated_at`   DATETIME        NOT NULL                COMMENT '更新时间',
    `deleted_at`   DATETIME        DEFAULT NULL            COMMENT '软删除时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_order_no` (`order_no`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_status` (`status`),
    KEY `idx_created_at` (`created_at`),
    KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单表';

-- ============================================================
-- 订单明细表
-- ============================================================
DROP TABLE IF EXISTS `t_order_item`;
CREATE TABLE `t_order_item` (
    `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `order_id`     BIGINT UNSIGNED NOT NULL                COMMENT '订单ID',
    `product_id`   BIGINT UNSIGNED NOT NULL                COMMENT '商品ID',
    `product_name` VARCHAR(100)    NOT NULL                COMMENT '商品名称快照',
    `price`        DECIMAL(10,2)   NOT NULL                COMMENT '单价快照',
    `quantity`     INT             NOT NULL                COMMENT '数量',
    `subtotal`     DECIMAL(12,2)   NOT NULL                COMMENT '小计',
    `created_at`   DATETIME        NOT NULL                COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_order_id` (`order_id`),
    KEY `idx_product_id` (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单明细表';

-- ============================================================
-- 示例数据（可选）
-- ============================================================
INSERT INTO `t_product` (`name`, `description`, `price`, `stock`, `category`, `status`, `created_at`, `updated_at`)
VALUES
    ('iPhone 15', '苹果手机',      5999.00, 100, '手机', 1, NOW(), NOW()),
    ('MacBook Pro', '苹果笔记本',  14999.00, 50,  '电脑', 1, NOW(), NOW()),
    ('AirPods Pro', '苹果耳机',    1899.00, 200, '配件', 1, NOW(), NOW());
