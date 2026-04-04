CREATE TABLE `t_sys_user`  (
 `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
 `user_name` varchar(60) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '用户名',
 `mobile` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '中国手机不带国家代码，国际手机号格式为：国家代码-手机号',
 `user_nickname` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '用户昵称',
 `birthday` int(11) NOT NULL DEFAULT 0 COMMENT '生日',
 `user_password` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '登录密码;cmf_password加密',
 `user_salt` char(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '加密盐',
 `user_status` tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '用户状态;0:禁用,1:正常,2:未验证',
 `user_email` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '用户登录邮箱',
 `sex` tinyint(2) NOT NULL DEFAULT 0 COMMENT '性别;0:保密,1:男,2:女',
 `avatar` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '用户头像',
 `dept_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '部门id',
 `remark` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '备注',
 `is_admin` tinyint(4) NOT NULL DEFAULT 1 COMMENT '是否后台管理员 1 是  0   否',
 `address` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '联系地址',
 `describe` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT ' 描述信息',
 `last_login_ip` varchar(15) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '最后登录ip',
 `last_login_time` datetime NULL DEFAULT NULL COMMENT '最后登录时间',
 `created_at` datetime NULL DEFAULT NULL COMMENT '创建时间',
 `updated_at` datetime NULL DEFAULT NULL COMMENT '更新时间',
 `deleted_at` datetime NULL DEFAULT NULL COMMENT '删除时间',
 PRIMARY KEY (`id`) USING BTREE,
 UNIQUE INDEX `user_login`(`user_name`, `deleted_at`) USING BTREE,
 UNIQUE INDEX `mobile`(`mobile`, `deleted_at`) USING BTREE,
 INDEX `user_nickname`(`user_nickname`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 43 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '用户表' ROW_FORMAT = COMPACT;


DROP TABLE IF EXISTS `t_sys_role`;
CREATE TABLE t_sys_role (
      id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '角色ID',
      role_code VARCHAR(50) NOT NULL UNIQUE COMMENT '角色编码（如：ADMIN, MANAGER）',
      role_name VARCHAR(50) NOT NULL COMMENT '角色名称（如：管理员，部门经理）',
      role_level INT DEFAULT 0 COMMENT '角色级别（数值越小级别越高）',
      status TINYINT DEFAULT 1 COMMENT '状态：0-禁用，1-启用',
      remark VARCHAR(500) COMMENT '备注',
      created_by VARCHAR(50) COMMENT '创建人',
      created_time DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
      updated_by VARCHAR(50) COMMENT '更新人',
      updated_time DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
      deleted TINYINT DEFAULT 0 COMMENT '逻辑删除：0-未删除，1-已删除',
      INDEX idx_role_code (role_code),
      INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色表';

CREATE TABLE t_sys_permission (
        id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '权限ID',
        parent_id BIGINT DEFAULT 0 COMMENT '父权限ID（用于树形结构）',
        permission_code VARCHAR(100) NOT NULL UNIQUE COMMENT '权限编码（如：user:add, user:query）',
        permission_name VARCHAR(50) NOT NULL COMMENT '权限名称（如：新增用户，查询用户）',
        permission_type TINYINT NOT NULL COMMENT '权限类型：1-菜单，2-按钮，3-API接口',
        url VARCHAR(255) COMMENT '菜单路径或API接口URL',
        method VARCHAR(10) COMMENT '请求方法：GET,POST,PUT,DELETE（API权限时使用）',
        icon VARCHAR(100) COMMENT '菜单图标',
        sort_order INT DEFAULT 0 COMMENT '排序序号',
        status TINYINT DEFAULT 1 COMMENT '状态：0-禁用，1-启用',
        remark VARCHAR(500) COMMENT '备注',
        created_by VARCHAR(50) COMMENT '创建人',
        created_time DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
        updated_by VARCHAR(50) COMMENT '更新人',
        updated_time DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
        deleted TINYINT DEFAULT 0 COMMENT '逻辑删除：0-未删除，1-已删除',
        INDEX idx_parent_id (parent_id),
        INDEX idx_permission_code (permission_code),
        INDEX idx_type (permission_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='权限表';


CREATE TABLE t_sys_user_role (
       id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
       user_id BIGINT NOT NULL COMMENT '用户ID',
       role_id BIGINT NOT NULL COMMENT '角色ID',
       created_by VARCHAR(50) COMMENT '创建人',
       created_time DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
       UNIQUE KEY uk_user_role (user_id, role_id) COMMENT '联合唯一索引，防止重复关联',
       INDEX idx_user_id (user_id),
       INDEX idx_role_id (role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户角色关联表';



CREATE TABLE t_sys_role_permission (
         id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
         role_id BIGINT NOT NULL COMMENT '角色ID',
         permission_id BIGINT NOT NULL COMMENT '权限ID',
         created_by VARCHAR(50) COMMENT '创建人',
         created_time DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
         UNIQUE KEY uk_role_permission (role_id, permission_id) COMMENT '联合唯一索引，防止重复关联',
         INDEX idx_role_id (role_id),
         INDEX idx_permission_id (permission_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色权限关联表';


-- =============================================
-- 部门表
-- =============================================
DROP TABLE IF EXISTS `sys_dept`;
CREATE TABLE `t_sys_dept` (
            `id` BIGINT(20) NOT NULL AUTO_INCREMENT COMMENT '部门ID',
            `parent_id` BIGINT(20) DEFAULT 0 COMMENT '父部门ID（0表示顶级部门）',
            `ancestors` VARCHAR(500) DEFAULT '' COMMENT '祖级列表（如：0,100,200）',
            `dept_code` VARCHAR(50) NOT NULL COMMENT '部门编码（唯一标识）',
            `dept_name` VARCHAR(100) NOT NULL COMMENT '部门名称',
            `dept_type` TINYINT(1) DEFAULT 1 COMMENT '部门类型：1-公司，2-事业部，3-部门，4-小组',
            `leader_id` BIGINT(20) DEFAULT NULL COMMENT '负责人ID（关联sys_user表）',
            `leader_name` VARCHAR(50) DEFAULT NULL COMMENT '负责人姓名（冗余字段，便于查询）',
            `phone` VARCHAR(20) DEFAULT NULL COMMENT '联系电话',
            `email` VARCHAR(100) DEFAULT NULL COMMENT '邮箱',
            `address` VARCHAR(255) DEFAULT NULL COMMENT '办公地址',
            `sort_order` INT(11) DEFAULT 0 COMMENT '排序序号',
            `status` TINYINT(1) DEFAULT 1 COMMENT '状态：0-禁用，1-启用',
            `remark` VARCHAR(500) DEFAULT NULL COMMENT '备注',
            `created_by` VARCHAR(50) DEFAULT NULL COMMENT '创建人',
            `created_time` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
            `updated_by` VARCHAR(50) DEFAULT NULL COMMENT '更新人',
            `updated_time` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
            `deleted` TINYINT(1) DEFAULT 0 COMMENT '逻辑删除：0-未删除，1-已删除',
            PRIMARY KEY (`id`),
            UNIQUE INDEX `uk_dept_code` (`dept_code`),
            INDEX `idx_parent_id` (`parent_id`),
            INDEX `idx_status` (`status`),
            INDEX `idx_ancestors` (`ancestors`(191))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='部门表';



CREATE TABLE `t_sys_login_log`  (
              `info_id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '访问ID',
              `login_name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '登录账号',
              `ipaddr` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '登录IP地址',
              `login_location` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '登录地点',
              `browser` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '浏览器类型',
              `os` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '操作系统',
              `status` tinyint(4) NULL DEFAULT 0 COMMENT '登录状态（0成功 1失败）',
              `msg` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '提示消息',
              `login_time` datetime NULL DEFAULT NULL COMMENT '登录时间',
              `module` varchar(30) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '登录模块',
              PRIMARY KEY (`info_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '系统访问记录' ROW_FORMAT = COMPACT;
