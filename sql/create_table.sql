CREATE TABLE `tunnel_server` (
`id` bigint NOT NULL AUTO_INCREMENT,
`user_id` bigint not null,
`token` varchar(255) not null,
`deploy` int not null  default 1,
`server_config` text,
`client_config` text,
`create_at` bigint NOT NULL DEFAULT '0',
`update_at` bigint NOT NULL DEFAULT '0',
PRIMARY KEY (`id`),
UNIQUE unique_user(`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

CREATE TABLE `tunnel_addr` (
 `id` bigint NOT NULL AUTO_INCREMENT,
 `user_id` bigint not null,
 `server_id` bigint not null ,
 `app_id` bigint NOT NULL DEFAULT '0',
 `ip` varchar(255) not null,
 `port` int not null ,
 `port_type` varchar(32) not null ,
 `create_at` bigint NOT NULL DEFAULT '0',
 `update_at` bigint NOT NULL DEFAULT '0',
 PRIMARY KEY (`id`),
 KEY `index_server` (`server_id`),
 KEY `index_user` (`user_id`),
 KEY `index_ip_port` (`ip`,`port`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

CREATE TABLE `tunnel_app` (
 `id` bigint NOT NULL AUTO_INCREMENT,
 `user_id` bigint not null,
 `server_id` bigint not null ,
 `name` varchar(255) NOT NULL ,
 `type` varchar(32) NOT NULL ,
 `proxy_type` varchar(32) NOT NULL ,
 `local_ip` varchar(255) NOT NULL DEFAULT '',
 `local_port` int NOT NULL DEFAULT '0',
 `custom_domains` varchar(512) NOT NULL DEFAULT '',
 `entry_domain` varchar(255) NOT NULL DEFAULT '',
 `entry_port` int NOT NULL DEFAULT '0',
 `proxy` varchar(255) NOT NULL DEFAULT '',
 `proxy_port` int NOT NULL DEFAULT '0',
 `create_at` bigint NOT NULL DEFAULT '0',
 `update_at` bigint NOT NULL DEFAULT '0',
 PRIMARY KEY (`id`),
 KEY `index_server` (`server_id`),
 KEY `index_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

CREATE TABLE `tunnel_port_range` (
 `id` bigint NOT NULL AUTO_INCREMENT,
 `ip` varchar(255) NOT NULL ,
 `min_port` int NOT NULL ,
 `curr_port` int NOT NULL DEFAULT '0',
 `max_port` int NOT NULL ,
 `create_at` bigint NOT NULL DEFAULT '0',
 `update_at` bigint NOT NULL  DEFAULT '0',
 PRIMARY KEY (`id`),
 KEY `index_ip` (`ip`)
)ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci