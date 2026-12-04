-- 2026-11-25:为「一键清除部署数据」接口建权限
-- 接口:POST /api/codeDeploy/operation-logs/clear(按时间范围清部署日志 + 代码包 + 对象存储文件)
-- 挂在「部署日志」菜单(code=operationLog)下
-- SyncRoutes 推断 moduleCode=operation-logs 匹配不到 menu.code,会 skip,这里手写补齐
--
-- 执行位置:生产 MySQL 8.0 容器(go_server_mysql)
--   docker exec -i go_server_mysql mysql -uroot -p123456 go_server < 2026_11_25_deploy_cleanup_perm.sql
--   或宿主机: mysql -h127.0.0.1 -P13306 -uroot -p123456 go_server < 2026_11_25_deploy_cleanup_perm.sql
--
-- 执行后:超管重新登录,或 INCR Redis key "role_perm_version:1" 让已有 token 懒重载权限

USE go_server;

-- 1) operation(menu_id 按 code 查,不写死 id —— 不同环境菜单 id 可能不同)
INSERT INTO go_admin_menu_operations
  (menu_id, name, method, path, created_at, updated_at)
SELECT m.id, '一键清除部署数据', 'POST', '/api/codeDeploy/operation-logs/clear', NOW(), NOW()
FROM go_admin_menus m
WHERE m.code = 'operationLog' AND m.deleted_at IS NULL
ON DUPLICATE KEY UPDATE name = VALUES(name), updated_at = NOW();

-- 2) 给超管 role_id=1 关联(这张表没有唯一索引,自己判重)
INSERT INTO go_admin_role_operations (role_id, route_id)
SELECT 1, o.id
FROM go_admin_menu_operations o
WHERE o.path = '/api/codeDeploy/operation-logs/clear'
  AND NOT EXISTS (
    SELECT 1 FROM (SELECT role_id, route_id FROM go_admin_role_operations) ro
    WHERE ro.role_id = 1 AND ro.route_id = o.id
  );

-- 3) 自校验:operation 行 + 超管关联
SELECT o.id, o.menu_id, m.code AS menu_code, o.method, o.path, o.name
FROM go_admin_menu_operations o
LEFT JOIN go_admin_menus m ON m.id = o.menu_id
WHERE o.path = '/api/codeDeploy/operation-logs/clear';

SELECT ro.role_id, r.name AS role_name, ro.route_id
FROM go_admin_role_operations ro
LEFT JOIN go_admin_roles r ON r.id = ro.role_id
WHERE ro.route_id = (
  SELECT id FROM go_admin_menu_operations
  WHERE path = '/api/codeDeploy/operation-logs/clear'
  LIMIT 1
);
