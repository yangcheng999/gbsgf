-- MySQL dump 10.13  Distrib 8.0.38, for macos14 (arm64)
--
-- Host: localhost    Database: gbsgf
-- ------------------------------------------------------
-- Server version	8.4.2

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `area`
--

DROP TABLE IF EXISTS `area`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `area` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `name` varchar(255) DEFAULT NULL,
  `parent_id` bigint DEFAULT NULL,
  `sort_idx` int DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `area`
--

LOCK TABLES `area` WRITE;
/*!40000 ALTER TABLE `area` DISABLE KEYS */;
INSERT INTO `area` VALUES (1,'aaaccc',-1,0),(2,'bbb',-1,0);
/*!40000 ALTER TABLE `area` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `cascaded_platform`
--

DROP TABLE IF EXISTS `cascaded_platform`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `cascaded_platform` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `enable` tinyint(1) DEFAULT '0',
  `name` varchar(255) DEFAULT NULL,
  `server_gb_id` varchar(50) NOT NULL,
  `server_gb_domain` varchar(50) DEFAULT NULL,
  `server_ip` varchar(50) DEFAULT NULL,
  `server_port` int DEFAULT NULL,
  `client_ip` varchar(50) DEFAULT NULL,
  `client_port` int DEFAULT NULL,
  `username` varchar(255) DEFAULT NULL,
  `password` varchar(50) DEFAULT NULL,
  `expires` varchar(50) DEFAULT NULL,
  `keep_timeout` varchar(50) DEFAULT NULL,
  `transport` varchar(50) DEFAULT NULL,
  `civil_code` varchar(50) DEFAULT NULL,
  `manufacturer` varchar(255) DEFAULT NULL,
  `model` varchar(255) DEFAULT NULL,
  `address` varchar(255) DEFAULT NULL,
  `character_set` varchar(50) DEFAULT NULL,
  `rtcp` tinyint(1) DEFAULT '0',
  `on_line` tinyint(1) DEFAULT '0',
  `register_way` int DEFAULT NULL,
  `secrecy` int DEFAULT NULL,
  `create_time` varchar(50) DEFAULT NULL,
  `update_time` varchar(50) DEFAULT NULL,
  `catalog_with_platform` int DEFAULT '1',
  `catalog_with_group` int DEFAULT '1',
  `catalog_with_region` int DEFAULT '1',
  `auto_push_channel` tinyint(1) DEFAULT '1',
  PRIMARY KEY (`id`),
  UNIQUE KEY `id` (`id`),
  UNIQUE KEY `server_gb_id_UNIQUE` (`server_gb_id`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `cascaded_platform`
--

LOCK TABLES `cascaded_platform` WRITE;
/*!40000 ALTER TABLE `cascaded_platform` DISABLE KEYS */;
INSERT INTO `cascaded_platform` VALUES (1,0,'210WVP','34020000002000000011','3402000000','192.168.1.210',5060,'192.168.1.250',6001,'34020000002000000001','12345678','3600','','','','','','','',1,0,0,0,'2025-07-27 21:23:31','2025-08-28 13:44:32',0,0,0,1);
/*!40000 ALTER TABLE `cascaded_platform` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `cascaded_platform_ch`
--

DROP TABLE IF EXISTS `cascaded_platform_ch`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `cascaded_platform_ch` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `cas_plat_id` bigint NOT NULL,
  `plat_chan_id` bigint NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `cascaded_platform_ch`
--

LOCK TABLES `cascaded_platform_ch` WRITE;
/*!40000 ALTER TABLE `cascaded_platform_ch` DISABLE KEYS */;
INSERT INTO `cascaded_platform_ch` VALUES (4,1,1);
/*!40000 ALTER TABLE `cascaded_platform_ch` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `channel`
--

DROP TABLE IF EXISTS `channel`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `channel` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `root_id` varchar(50) NOT NULL,
  `device_id` varchar(50) NOT NULL,
  `name` varchar(255) DEFAULT NULL,
  `manufacturer` varchar(50) DEFAULT NULL,
  `model` varchar(50) DEFAULT NULL,
  `owner` varchar(50) DEFAULT NULL,
  `civil_code` varchar(50) DEFAULT NULL,
  `block` varchar(50) DEFAULT NULL,
  `address` varchar(50) DEFAULT NULL,
  `parental` int DEFAULT NULL,
  `parent_id` varchar(100) DEFAULT NULL,
  `safety_way` int DEFAULT NULL,
  `register_way` int DEFAULT NULL,
  `secrecy` int DEFAULT NULL,
  `status` varchar(50) DEFAULT NULL,
  `longitude` double DEFAULT NULL,
  `latitude` double DEFAULT NULL,
  `ptz_type` int DEFAULT NULL,
  `business_group_id` varchar(255) DEFAULT NULL,
  `create_time` varchar(50) NOT NULL,
  `update_time` varchar(50) NOT NULL,
  `channel_type` int DEFAULT '0',
  `subscribe_mobile_position` int DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `id` (`id`),
  UNIQUE KEY `root_device_unique` (`device_id`,`root_id`)
) ENGINE=InnoDB AUTO_INCREMENT=45 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `channel`
--

LOCK TABLES `channel` WRITE;
/*!40000 ALTER TABLE `channel` DISABLE KEYS */;
INSERT INTO `channel` VALUES (2,'34020000002000000011','32','江苏省','','','','','','',0,'',0,0,0,'',0,0,0,'','2025-09-08 10:46:54','2025-09-08 10:46:54',1,0),(3,'34020000002000000011','3203','徐州市','','','','','','',0,'',0,0,0,'',0,0,0,'','2025-09-08 10:46:54','2025-09-08 10:46:54',1,0),(5,'34020000002000000011','32032401','农业局','','','','','','',0,'',0,0,0,'',0,0,0,'','2025-09-08 10:46:54','2025-09-08 10:46:54',1,0),(6,'34020000002000000011','32010201','南京地测试','','','','','','',0,'',0,0,0,'',0,0,0,'','2025-09-08 10:46:54','2025-09-08 10:46:54',1,0),(7,'34020000002000000011','11010101002157000001','测试','','','','','','',0,'34020000002000000011',0,0,0,'',0,0,0,'','2025-09-08 10:46:54','2025-09-08 10:46:54',2,0),(8,'34020000002000000011','11010101002167000001','测试1','','','','','','',0,'',0,0,0,'',0,0,0,'11010101002157000001','2025-09-08 10:46:54','2025-09-08 10:46:54',3,0),(9,'34020000002000000011','11010101002167000003','测试1-1','','','','','','',0,'11010101002167000001',0,0,0,'',0,0,0,'11010101002157000001','2025-09-08 10:46:54','2025-09-08 10:46:54',3,0),(10,'34020000002000000011','34020000001310000001','海康IPC217','','','','32032401','','',1,'11010101002167000003',0,0,0,'',0,0,0,'','2025-09-08 10:46:54','2025-09-08 10:46:54',0,0),(11,'34020000002000000011','34020000001310000009','HappytimeChannel1','Happytimesoft','IPC','Owner','32010201','','Address',0,'34020000001110000002',0,1,0,'ON',0,0,0,'','2025-09-08 10:46:54','2025-09-08 10:46:54',0,0),(12,'34020000002000000011','34020000001370000001','海康IPC217-音频通道','','','','','','',0,'34020000001310000001',0,0,0,'',0,0,0,'','2025-09-08 10:46:54','2025-09-08 10:46:54',0,0),(13,'34020000001110000002','34020000001310000002','HappytimeChannel1','Happytimesoft','IPC','Owner','3402000000','','Address',0,'34020000001110000002',0,1,0,'ON',0,0,0,'','2025-09-13 14:49:43','2025-09-13 14:49:43',0,0),(14,'34020000002000000011','34020000001310000002','海康通道测试','','','','3203','','',0,'',0,0,0,'',0,0,0,'','2025-09-08 10:46:54','2025-10-09 13:27:37',0,0);
/*!40000 ALTER TABLE `channel` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `device`
--

DROP TABLE IF EXISTS `device`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `device` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `device_id` varchar(50) NOT NULL,
  `name` varchar(255) DEFAULT NULL,
  `manufacturer` varchar(255) DEFAULT NULL,
  `model` varchar(255) DEFAULT NULL,
  `firmware` varchar(255) DEFAULT NULL,
  `transport` varchar(50) DEFAULT NULL,
  `stream_mode` varchar(50) DEFAULT NULL,
  `on_line` tinyint(1) DEFAULT '0',
  `register_time` varchar(50) DEFAULT NULL,
  `keepalive_time` varchar(50) DEFAULT NULL,
  `ip` varchar(50) DEFAULT NULL,
  `port` int DEFAULT NULL,
  `create_time` varchar(50) DEFAULT NULL,
  `update_time` varchar(50) DEFAULT NULL,
  `expires` int DEFAULT NULL,
  `subscribe_cycle_for_catalog` int DEFAULT '0',
  `subscribe_cycle_for_mobile_position` int DEFAULT '0',
  `mobile_position_submission_interval` int DEFAULT '5',
  `subscribe_cycle_for_alarm` int DEFAULT '0',
  `host_address` varchar(50) DEFAULT NULL,
  `charset` varchar(50) DEFAULT NULL,
  `ssrc_check` tinyint(1) DEFAULT '0',
  `geo_coord_sys` varchar(50) DEFAULT NULL,
  `media_server_id` varchar(50) DEFAULT 'auto',
  `custom_name` varchar(255) DEFAULT NULL,
  `sdp_ip` varchar(50) DEFAULT NULL,
  `local_ip` varchar(50) DEFAULT NULL,
  `password` varchar(255) DEFAULT NULL,
  `as_message_channel` tinyint(1) DEFAULT '0',
  `heart_beat_interval` int DEFAULT NULL,
  `heart_beat_count` int DEFAULT NULL,
  `position_capability` int DEFAULT NULL,
  `broadcast_push_after_ack` tinyint(1) DEFAULT '0',
  `server_id` varchar(255) DEFAULT NULL,
  `ch_show_type` tinyint DEFAULT '0',
  `area_id` int DEFAULT '-1',
  PRIMARY KEY (`id`),
  UNIQUE KEY `id` (`id`),
  UNIQUE KEY `uk_device_device` (`device_id`)
) ENGINE=InnoDB AUTO_INCREMENT=16 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `device`
--

LOCK TABLES `device` WRITE;
/*!40000 ALTER TABLE `device` DISABLE KEYS */;
INSERT INTO `device` VALUES (11,'34020000002000000011','Happytimesoft','','','','UDP','UDP',0,NULL,NULL,'127.0.0.1',5061,'2006-01-02 15:04:05','2025-10-08 12:18:41',3600,3,2,5,1,'127.0.0.1:5061','GB2312',0,'WGS84','123',NULL,'127.0.0.1','127.0.0.1','12345678',0,60,3,0,0,'',1,1),(15,'34020000001110000002','IPC217中文测试','','','','UDP','UDP',1,'2025-08-28 19:11:35','2025-08-28 19:17:41','192.168.1.217',5060,'2025-08-25 09:14:40','2025-10-08 12:11:17',3600,0,0,5,0,'192.168.1.217:5060','',1,'WGS84','I1s9zWL5rTVnImkz',NULL,'192.168.1.250','192.168.1.250','12345678',0,60,5,0,0,'',2,2);
/*!40000 ALTER TABLE `device` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `gbsgf_blacklist`
--

DROP TABLE IF EXISTS `gbsgf_blacklist`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gbsgf_blacklist` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '黑名单ID',
  `ip` varchar(100) DEFAULT '' COMMENT 'IP地址',
  `remark` varchar(500) DEFAULT NULL COMMENT '备注',
  `status` tinyint(1) DEFAULT '1' COMMENT '状态',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE KEY `name` (`ip`)
) ENGINE=InnoDB AUTO_INCREMENT=9 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统_访问黑名单';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `gbsgf_blacklist`
--

LOCK TABLES `gbsgf_blacklist` WRITE;
/*!40000 ALTER TABLE `gbsgf_blacklist` DISABLE KEYS */;
INSERT INTO `gbsgf_blacklist` VALUES (2,'29.162.138.91','',2,'2022-10-01 22:02:09','2022-10-01 22:39:23'),(3,'19.162.138.94','指定IP',1,'2022-10-01 14:02:09','2023-01-20 23:11:43'),(5,'19.162.138.91,19.162.138.96','多个IP',1,'2022-10-01 14:02:09','2023-01-20 23:11:36'),(6,'19.160.138.0/24','IP段',1,'2022-10-01 14:02:09','2023-01-20 23:11:30'),(7,'29.160.138.0-29.160.138.5','IP范围',1,'2022-10-01 14:02:09','2023-04-27 23:30:46');
/*!40000 ALTER TABLE `gbsgf_blacklist` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `gbsgf_dict_data`
--

DROP TABLE IF EXISTS `gbsgf_dict_data`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gbsgf_dict_data` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '字典数据ID',
  `label` varchar(100) DEFAULT NULL COMMENT '字典标签',
  `value` varchar(100) DEFAULT NULL COMMENT '字典键值',
  `value_type` varchar(255) NOT NULL DEFAULT 'string' COMMENT '键值数据类型：string,int,uint,bool,datetime,date',
  `type` varchar(100) DEFAULT NULL COMMENT '字典类型',
  `list_class` varchar(100) DEFAULT NULL COMMENT '表格回显样式',
  `is_default` tinyint(1) DEFAULT '2' COMMENT '是否为系统默认',
  `sort` int DEFAULT '0' COMMENT '字典排序',
  `remark` varchar(500) DEFAULT NULL COMMENT '备注',
  `status` tinyint(1) DEFAULT '1' COMMENT '状态',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `dict_data_idx` (`type`)
) ENGINE=InnoDB AUTO_INCREMENT=180 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统_字典数据';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `gbsgf_dict_data`
--

LOCK TABLES `gbsgf_dict_data` WRITE;
/*!40000 ALTER TABLE `gbsgf_dict_data` DISABLE KEYS */;
INSERT INTO `gbsgf_dict_data` VALUES (1,'男','1','int','sys_user_sex','success',1,10,'性别男',1,'2021-01-30 13:27:43','2023-04-27 23:24:58'),(2,'女','2','int','sys_user_sex','warning',1,20,'性别女',1,'2021-01-30 13:27:43','2023-01-06 09:45:21'),(3,'保密','3','int','sys_user_sex','error',1,30,'性别保密',1,'2021-01-30 13:27:43','2023-01-06 09:45:18'),(6,'正常','1','int','sys_normal_disable','success',1,10,'正常状态',1,'2021-01-30 13:27:43','2023-01-18 09:52:44'),(7,'停用','2','int','sys_normal_disable','warning',1,20,'停用状态',1,'2021-01-30 13:27:43','2023-01-18 09:52:48'),(8,'正常','1','int','sys_job_status','primary',1,10,'正常状态',1,'2021-01-30 13:27:43','2023-01-18 09:53:48'),(9,'暂停','2','int','sys_job_status','error',1,20,'停用状态',1,'2021-01-30 13:27:43','2023-01-18 09:53:53'),(10,'默认','DEFAULT','string','sys_job_group','',1,10,'默认分组',1,'2021-01-30 13:27:43',NULL),(11,'系统','SYSTEM','string','sys_job_group','',1,20,'系统分组',1,'2021-01-30 13:27:43',NULL),(14,'通知','1','int','sys_notice_type','warning',1,10,'通知',1,'2021-01-30 13:27:43','2023-01-05 20:06:47'),(15,'公告','2','int','sys_notice_type','error',1,20,'公告',1,'2021-01-30 13:27:43','2023-01-26 12:08:52'),(18,'新增','1','int','sys_oper_type','info',0,10,'新增操作',1,'2021-01-30 13:27:43',NULL),(19,'修改','2','int','sys_oper_type','info',0,20,'修改操作',1,'2021-01-30 13:27:43',NULL),(20,'删除','3','int','sys_oper_type','error',0,30,'删除操作',1,'2021-01-30 13:27:43',NULL),(21,'授权','4','int','sys_oper_type','primary',0,40,'授权操作',1,'2021-01-30 13:27:43',NULL),(22,'导出','5','int','sys_oper_type','warning',0,50,'导出操作',1,'2021-01-30 13:27:43',NULL),(23,'导入','6','int','sys_oper_type','warning',0,60,'导入操作',1,'2021-01-30 13:27:43',NULL),(24,'强退','7','int','sys_oper_type','error',0,70,'强退操作',1,'2021-01-30 13:27:43',NULL),(25,'生成代码','8','int','sys_oper_type','warning',0,80,'生成操作',1,'2021-01-30 13:27:43',NULL),(26,'清空数据','9','int','sys_oper_type','error',0,90,'清空操作',1,'2021-01-30 13:27:43',NULL),(28,'校验','11','int','sys_oper_type',NULL,0,110,'校验',1,'2021-10-04 22:40:50','2021-10-04 22:50:02'),(80,'查询','10','int','sys_oper_type',NULL,0,100,'查询',1,'2021-10-04 22:37:38','2021-10-04 22:49:32'),(88,'GET','GET','string','sys_oper_method','',0,10,'',1,'2022-01-25 10:16:46','2022-01-25 10:16:46'),(89,'POST','POST','string','sys_oper_method','',0,20,'',1,'2022-01-25 10:16:54','2022-01-25 10:16:54'),(90,'请求失败','-1','int','req_code','warning',0,20,'通用错误码',1,'2022-01-25 10:23:34','2023-01-06 09:58:17'),(91,'请求成功','0','int','req_code','success',0,10,'通用成功码',1,'2022-01-25 10:23:54','2023-01-06 09:58:14'),(92,'内部发生错误','50','int','req_code','error',0,30,'内部错误',1,'2022-01-25 10:24:06','2023-01-06 09:56:31'),(95,'不允许的操作','59','int','req_code','error',0,60,'当前操作的给定参数无效',1,'2022-01-25 10:24:38','2023-01-06 09:56:00'),(103,'没有授权登录','61','int','req_code','warning',0,140,'未授权',1,'2022-01-25 10:26:12','2023-01-06 09:55:50'),(109,'业务验证失败','300','int','req_code','warning',0,200,'业务验证失败',1,'2022-01-25 10:27:51','2023-01-06 09:56:51'),(110,'大于50ms','50','int64','req_take_up_time','success',0,10,'',1,'2022-01-25 15:51:45','2023-01-06 09:59:50'),(111,'大于100ms','100','int64','req_take_up_time','success',0,20,'',1,'2022-01-25 15:51:57','2023-01-06 09:59:53'),(112,'大于200ms','200','int64','req_take_up_time','info',0,30,'',1,'2022-01-25 15:52:21','2023-01-06 09:59:57'),(113,'大于500ms','500','int64','req_take_up_time','warning',0,40,'',1,'2022-01-25 15:52:32','2023-01-06 10:00:02'),(114,'大于1000ms','1000','int64','req_take_up_time','error',0,50,'',1,'2022-01-25 15:52:57','2023-01-06 10:00:06'),(115,'大于5000ms','5000','int64','req_take_up_time','error',0,60,'',1,'2022-01-24 23:54:15','2023-01-06 10:00:10'),(116,'开启','1','int','sys_switch','info',1,10,'系统开关开启',1,'2021-01-30 13:27:43','2022-12-27 00:00:00'),(117,'关闭','2','int','sys_switch','warning',1,20,'系统开关关闭',1,'2021-01-30 13:27:43','2022-12-27 00:00:00'),(118,'PC端','1','int','sys_user_channel','info',0,80,'用户来源',1,'2021-01-30 13:27:43','2023-01-05 17:01:21'),(119,'移动端','2','int','sys_user_channel','success',0,80,'用户来源',1,'2021-01-30 13:27:43','2023-01-05 16:52:48'),(120,'微信','3','int','sys_user_channel','warning',0,80,'用户来源',1,'2021-01-30 13:27:43','2023-01-05 16:52:43'),(121,'抖音','4','int','sys_user_channel','error',0,80,'用户来源',1,'2021-01-30 13:27:43','2023-01-05 16:52:39'),(122,'音乐','1','int','sys_user_hobby','error',0,80,'爱好类型',1,'2021-01-30 13:27:43','2023-01-06 09:45:11'),(123,'读书','2','int','sys_user_hobby','info',0,80,'爱好类型',1,'2021-01-30 13:27:43','2023-01-06 09:45:08'),(124,'游泳','3','int','sys_user_hobby','warning',0,80,'爱好类型',1,'2021-01-30 13:27:43','2023-01-06 09:45:05'),(125,'本地存储','local','string','config_upload_drive','info',1,10,'',1,'2022-12-30 17:57:50','2023-01-06 10:02:31'),(126,'ucloud','ucloud','string','config_upload_drive','success',1,20,'',1,'2022-12-30 17:58:26','2022-12-30 17:58:26'),(127,'DEBU','DEBU','string','sys_log_type','default',0,10,'',1,'2023-01-20 16:56:23','2023-01-20 16:56:23'),(128,'INFO','INFO','string','sys_log_type','info',0,20,'',1,'2023-01-20 16:56:34','2023-01-20 16:56:34'),(129,'WARN','WARN','string','sys_log_type','warning',0,30,'',1,'2023-01-20 16:56:47','2023-01-20 16:56:47'),(130,'ERRO','ERRO','string','sys_log_type','error',0,50,'',1,'2023-01-20 16:57:01','2023-01-20 16:57:01'),(131,'PANI','PANI','string','sys_log_type','error',0,60,'',1,'2023-01-20 16:57:23','2023-01-20 16:57:23'),(132,'FATA','FATA','string','sys_log_type','error',0,70,'',1,'2023-01-20 16:57:37','2023-01-20 16:57:37'),(133,'阿里云','aliyun','string','config_sms_drive','success',0,10,'',1,'2023-01-21 10:27:59','2023-01-21 10:27:59'),(134,'腾讯云','tencent','string','config_sms_drive','info',0,20,'',1,'2023-01-21 10:28:23','2023-01-21 10:28:23'),(135,'通用验证码','code','string','config_sms_template','info',0,10,'',1,'2023-01-21 10:28:39','2023-01-21 20:40:09'),(136,'登录','login','string','config_sms_template','success',0,20,'',1,'2023-01-21 10:28:48','2023-01-21 10:28:48'),(137,'注册','register','string','config_sms_template','warning',0,30,'',1,'2023-01-21 10:28:58','2023-01-21 10:28:58'),(138,'重置密码','resetPwd','string','config_sms_template','error',0,40,'',1,'2023-01-21 10:29:10','2023-01-21 10:29:10'),(139,'绑定手机号','bind','string','config_sms_template','info',0,50,'',1,'2023-01-21 10:29:22','2023-01-21 10:29:22'),(140,'申请提现','cash','string','config_sms_template','primary',0,60,'',1,'2023-01-21 10:29:36','2023-01-21 10:29:40'),(141,'私信','3','int','sys_notice_type','info',0,30,'',1,'2023-01-26 12:08:42','2023-01-26 12:08:42'),(142,'一般','1','int','sys_notice_tag','info',0,10,'',1,'2023-01-26 12:13:04','2023-01-26 12:16:07'),(143,'重要','2','int','sys_notice_tag','error',0,20,'',1,'2023-01-26 12:13:36','2023-01-26 12:13:36'),(144,'提醒','3','int','sys_notice_tag','warning',0,30,'',1,'2023-01-26 12:13:52','2023-01-26 12:13:52'),(145,'注意','4','int','sys_notice_tag','success',0,40,'',1,'2023-01-26 12:14:12','2023-01-26 12:14:12'),(146,'调试','5','int','sys_notice_tag','default',0,50,'',1,'2023-01-26 12:15:59','2023-01-26 12:15:59'),(147,'通用验证码','code','string','config_ems_template','info',0,10,'',1,'2023-01-21 10:28:39','2023-01-21 20:40:09'),(148,'登录','login','string','config_ems_template','success',0,20,'',1,'2023-01-21 10:28:48','2023-01-21 10:28:48'),(149,'注册','register','string','config_ems_template','warning',0,30,'',1,'2023-01-21 10:28:58','2023-01-21 10:28:58'),(150,'重置密码','resetPwd','string','config_ems_template','error',0,40,'',1,'2023-01-21 10:29:10','2023-01-21 10:29:10'),(151,'绑定手机号','bind','string','config_ems_template','info',0,50,'',1,'2023-01-21 10:29:22','2023-01-21 10:29:22'),(152,'申请提现','cash','string','config_ems_template','primary',0,60,'',1,'2023-01-21 10:29:36','2023-01-21 10:29:40'),(153,'富文本','text','string','config_ems_template','default',0,0,'自定义编辑邮件内容时使用',1,'2023-01-21 10:29:36','2023-05-29 14:30:49'),(154,'腾讯云','cos','string','config_upload_drive','info',1,30,'',1,'2022-12-30 17:58:26','2022-12-30 17:58:26'),(155,'阿里云','oss','string','config_upload_drive','info',1,40,'',1,'2022-12-30 17:58:26','2022-12-30 17:58:26'),(156,'七牛云','qiniu','string','config_upload_drive','success',1,50,'',1,'2022-12-30 17:58:26','2022-12-30 17:58:26'),(157,'minio','minio','string','config_upload_drive','default',0,60,'',1,'2023-11-11 16:45:12','2023-11-11 16:45:12'),(158,'目录','1','int','sys_menu_types','success',1,10,'',1,'2021-01-30 13:27:43','2023-04-27 23:24:58'),(159,'菜单','2','int','sys_menu_types','primary',1,20,'',1,'2021-01-30 13:27:43','2023-04-27 23:24:58'),(160,'按钮','3','int','sys_menu_types','info',1,30,'',1,'2021-01-30 13:27:43','2023-04-27 23:24:58'),(161,'主目录','LAYOUT','string','sys_menu_component','default',0,10,'',1,'2024-04-16 13:35:49','2024-04-16 13:35:49'),(162,'子目录','ParentLayout','string','sys_menu_component','default',0,20,'',1,'2024-04-16 13:36:04','2024-04-16 13:36:04'),(163,'内嵌链接','IFRAME','string','sys_menu_component','default',0,30,'',1,'2024-04-16 13:36:30','2024-04-16 13:36:30'),(164,'登录成功','1','int','sys_login_status','success',0,10,'',1,'2024-04-16 15:21:41','2024-04-16 15:21:41'),(165,'登录失败','2','int','sys_login_status','warning',0,20,'',1,'2024-04-16 15:22:02','2024-04-16 15:22:02'),(171,'UDP传输','UDP','string','sip_transport_type','primary',2,0,'',1,'2025-07-16 16:40:31','2025-07-16 16:54:33'),(172,'TCP传输','TCP','string','sip_transport_type','primary',2,10,'',1,'2025-07-16 16:41:02','2025-07-16 16:54:39'),(173,'UDP推流','UDP','string','stream_mode','primary',2,20,'',1,'2025-07-16 16:49:38','2025-07-16 18:38:20'),(174,'TCP被动','TCP-PASSIVE','string','stream_mode','primary',2,30,'',1,'2025-07-16 16:50:08','2025-07-16 18:39:36'),(175,'TCP主动','TCP-ACTIVE','string','stream_mode','primary',2,40,'',1,'2025-07-16 16:50:40','2025-07-16 18:39:43'),(176,'UTF8','UTF8','string','charset','primary',2,60,'',1,'2025-07-16 16:53:11','2025-07-16 16:55:47'),(177,'GB2312','GB2312','string','charset','primary',2,50,'',1,'2025-07-16 16:53:31','2025-07-16 16:55:42'),(178,'WGS84','WGS84','string','geoCoordSys','primary',2,70,'',1,'2025-07-18 18:52:21','2025-07-18 18:52:49'),(179,'GCJ02','GCJ02','string','geoCoordSys','primary',2,80,'',1,'2025-07-18 18:52:33','2025-07-18 18:52:55');
/*!40000 ALTER TABLE `gbsgf_dict_data` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `gbsgf_dict_type`
--

DROP TABLE IF EXISTS `gbsgf_dict_type`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gbsgf_dict_type` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '字典类型ID',
  `pid` bigint NOT NULL DEFAULT '0' COMMENT '父类字典类型ID',
  `name` varchar(100) DEFAULT '' COMMENT '字典类型名称',
  `type` varchar(100) DEFAULT '' COMMENT '字典类型',
  `sort` int DEFAULT '0' COMMENT '排序',
  `remark` varchar(500) DEFAULT NULL COMMENT '备注',
  `status` tinyint(1) DEFAULT '1' COMMENT '字典类型状态',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE KEY `dict_type` (`type`)
) ENGINE=InnoDB AUTO_INCREMENT=50 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统_字典类型';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `gbsgf_dict_type`
--

LOCK TABLES `gbsgf_dict_type` WRITE;
/*!40000 ALTER TABLE `gbsgf_dict_type` DISABLE KEYS */;
INSERT INTO `gbsgf_dict_type` VALUES (1,27,'用户性别','sys_user_sex',0,'用户性别列表',1,'2021-01-30 13:27:43','2021-03-24 11:38:47'),(2,28,'菜单类型','sys_menu_types',80,'',1,'2021-01-30 13:27:43','2023-02-26 00:46:18'),(3,28,'系统状态','sys_normal_disable',10,'系统状态列表',1,'2021-01-30 13:27:43',NULL),(4,26,'任务状态','sys_job_status',0,'任务状态列表',1,'2021-01-30 13:27:43',NULL),(5,26,'任务分组','sys_job_group',0,'任务分组列表',1,'2021-01-30 13:27:43',NULL),(7,29,'通知类型','sys_notice_type',0,'通知类型列表',1,'2021-01-30 13:27:43',NULL),(9,28,'操作类型','sys_oper_type',100,'',1,'2021-01-30 13:27:43','2023-02-26 00:48:01'),(22,25,'请求方式','sys_oper_method',0,'',1,'2022-01-24 11:33:16','2022-01-24 11:33:16'),(23,25,'请求状态码','req_code',0,'',1,'2022-01-25 10:22:40','2022-01-25 10:22:40'),(24,25,'请求耗时','req_take_up_time',0,'',1,'2022-01-25 15:51:19','2022-01-25 15:51:19'),(25,0,'请求枚举','req',40,'',1,'2022-01-24 11:33:16','2022-01-24 11:33:16'),(26,0,'任务枚举','job',30,'',1,'2022-01-24 11:33:16','2022-01-24 11:33:16'),(27,0,'组织枚举','org',20,'',1,'2022-01-24 11:33:16','2023-04-27 23:24:53'),(28,0,'系统枚举','sys',10,'',1,'2022-01-24 11:33:16','2023-02-26 00:33:13'),(29,0,'通知枚举','notice',50,'',1,'2022-01-24 11:33:16','2022-01-24 11:33:16'),(30,27,'用户爱好','sys_user_hobby',0,NULL,1,'2021-03-01 11:41:07','2021-03-01 11:41:07'),(31,27,'用户渠道','sys_user_channel',0,NULL,1,'2021-03-01 11:41:07','2021-03-01 11:41:07'),(32,0,'配置枚举','config',60,'',1,'2022-12-30 17:55:42','2023-05-29 14:47:01'),(33,32,'上传驱动','config_upload_drive',10,'',1,'2022-12-30 17:57:18','2022-12-30 17:57:18'),(34,28,'日志类型','sys_log_type',200,'',1,'2023-01-20 16:39:52','2023-02-24 17:40:45'),(35,32,'短信驱动','config_sms_drive',20,'',1,'2023-01-21 10:27:01','2023-01-21 10:27:01'),(36,32,'短信模板','config_sms_template',30,'',1,'2023-01-21 10:27:41','2023-01-21 10:27:41'),(37,29,'通知标签','sys_notice_tag',20,'',1,'2023-01-26 12:09:46','2023-01-26 12:09:46'),(38,32,'邮件模板','config_ems_template',40,'',1,'2023-02-04 12:53:07','2023-02-04 12:53:07'),(40,28,'系统开关','sys_switch',20,'',1,'2024-04-16 09:50:58','2024-04-16 09:50:58'),(41,28,'菜单组件','sys_menu_component',90,'',1,'2024-04-16 13:35:29','2024-04-16 13:35:29'),(42,28,'登录状态','sys_login_status',300,'',1,'2024-04-16 15:21:23','2024-04-16 15:21:23'),(45,0,'国标枚举','gb',0,NULL,1,'2025-07-16 16:35:16','2025-07-16 16:35:16'),(46,45,'信令传输通道类型','sip_transport_type',0,NULL,1,'2025-07-16 16:38:27','2025-07-16 16:38:27'),(47,45,'推流模式','stream_mode',10,NULL,1,'2025-07-16 16:49:06','2025-07-16 16:49:06'),(48,45,'字符集编码','charset',20,NULL,1,'2025-07-16 16:52:52','2025-07-16 16:52:52'),(49,45,'地理坐标系','geoCoordSys',50,NULL,1,'2025-07-18 18:51:57','2025-07-18 18:51:57');
/*!40000 ALTER TABLE `gbsgf_dict_type` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `gbsgf_menu`
--

DROP TABLE IF EXISTS `gbsgf_menu`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gbsgf_menu` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '菜单ID',
  `pid` bigint DEFAULT '0' COMMENT '父菜单ID',
  `level` int NOT NULL DEFAULT '1' COMMENT '关系树等级',
  `tree` varchar(255) DEFAULT NULL COMMENT '关系树',
  `title` varchar(64) NOT NULL COMMENT '菜单名称',
  `name` varchar(128) NOT NULL COMMENT '名称编码',
  `path` varchar(200) DEFAULT NULL COMMENT '路由地址',
  `icon` varchar(128) DEFAULT NULL COMMENT '菜单图标',
  `type` tinyint(1) NOT NULL DEFAULT '1' COMMENT '菜单类型（1目录 2菜单 3按钮）',
  `redirect` varchar(255) DEFAULT NULL COMMENT '重定向地址',
  `permissions` varchar(512) DEFAULT NULL COMMENT '菜单包含权限集合',
  `permission_name` varchar(64) DEFAULT NULL COMMENT '权限名称',
  `component` varchar(255) NOT NULL COMMENT '组件路径',
  `always_show` tinyint(1) DEFAULT '0' COMMENT '取消自动计算根路由模式',
  `active_menu` varchar(255) DEFAULT NULL COMMENT '高亮菜单编码',
  `is_root` tinyint(1) DEFAULT '0' COMMENT '是否跟路由',
  `is_frame` tinyint(1) DEFAULT '1' COMMENT '是否内嵌',
  `frame_src` varchar(512) DEFAULT NULL COMMENT '内联外部地址',
  `keep_alive` tinyint(1) DEFAULT '0' COMMENT '缓存该路由',
  `hidden` tinyint(1) DEFAULT '0' COMMENT '是否隐藏',
  `affix` tinyint(1) DEFAULT '0' COMMENT '是否固定',
  `sort` int DEFAULT '0' COMMENT '排序',
  `remark` varchar(255) DEFAULT NULL COMMENT '备注',
  `status` tinyint(1) DEFAULT '1' COMMENT '菜单状态',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `name` (`name`),
  KEY `pid` (`pid`),
  KEY `status` (`status`),
  KEY `type` (`type`)
) ENGINE=InnoDB AUTO_INCREMENT=2445 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='菜单权限';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `gbsgf_menu`
--

LOCK TABLES `gbsgf_menu` WRITE;
/*!40000 ALTER TABLE `gbsgf_menu` DISABLE KEYS */;
INSERT INTO `gbsgf_menu` VALUES (2047,0,1,'','Dashboard','Dashboard','/dashboard','DashboardOutlined',1,'/dashboard/console','dashboard','控制台','LAYOUT',0,'',0,1,'',0,0,0,10,'这是一个备注..',1,'2023-11-13 15:16:58','2022-07-17 11:40:03'),(2048,2047,2,'tr_2047 ','主控台','dashboard_console','console','',2,'','/console/stat','主控台','/dashboard/console/console',0,'',0,1,'',0,0,0,20,'',1,'2023-11-13 15:16:58','2022-07-17 11:45:09'),(2062,2068,2,'tr_2068 ','后台用户','user','user','',2,'','/role/list,/user/list','','/system/user/user',0,'',0,0,'',0,0,0,10,'',1,'2023-11-13 15:16:58','2022-09-16 06:09:25'),(2066,2068,2,'tr_2068 ','菜单权限','menu','menu','',2,'','/menu/list','','/system/menu/menu',0,'',0,0,'',0,0,0,10,'',1,'2023-11-13 15:16:58','2022-09-16 06:09:25'),(2067,2068,2,'tr_2068 ','角色权限','role','role','',2,'','/role/list,/role/getPermissions','','/system/role/role',0,'',0,0,'',0,0,0,10,'',1,'2023-11-13 15:16:58','2022-09-15 22:09:25'),(2068,0,1,'','系统设置','System','/system','SettingOutlined',1,'/system/config','','','LAYOUT',1,'',0,0,'',0,0,0,120,'',1,'2023-11-17 15:53:10','2022-09-15 09:17:57'),(2070,2068,2,'tr_2068 ','字典管理','system_dict','dict','',2,'','','','/system/dict/index',1,'',0,0,'',0,0,0,20,'',1,'2023-11-13 15:16:58','2022-09-16 17:33:05'),(2072,2068,2,'tr_2068 ','黑名单','system_blacklist','blacklist','',2,'','','','/system/blacklist/index',1,'',0,0,'',0,0,0,40,'',1,'2023-11-13 15:16:58','2022-09-16 17:34:01'),(2109,2062,3,'tr_2068 tr_2062 ','编辑用户','user_edit','user','',3,'','/user/edit,/user/view','','/',1,'',0,0,'',0,1,0,10,'',1,'2023-11-13 15:16:58','2022-11-22 23:49:17'),(2110,2062,3,'tr_2068 tr_2062 ','删除用户','user_delete','user','',3,'','/user/delete','','/',1,'',0,0,'',0,1,0,10,'',1,'2023-11-13 15:16:58','2022-11-23 21:34:51'),(2111,2062,3,'tr_2068 tr_2062 ','修改用户状态','user_status','user','',3,'','/user/status','','/',1,'',0,0,'',0,1,0,10,'',1,'2023-11-13 15:16:58','2022-11-23 21:35:48'),(2253,2070,3,'tr_2068 tr_2070 ','查看字典列表','dict_data_list','','',3,'','/dictType/tree,/dictData/list,/config/typeSelect','','',1,'',0,2,'',0,0,0,10,'',1,'2023-11-13 15:16:58','2023-04-27 23:21:47'),(2254,2070,3,'tr_2068 tr_2070 ','编辑字典','dict_data_edit','','',3,'','/dictData/edit','','',1,'',0,2,'',0,0,0,20,'',1,'2023-11-13 15:16:58','2023-04-27 23:22:15'),(2255,2070,3,'tr_2068 tr_2070 ','删除字典','dict_data_delete','','',3,'','/dictData/delete','','',1,'',0,2,'',0,0,0,30,'',1,'2023-11-13 15:16:58','2023-04-27 23:22:15'),(2256,2070,3,'tr_2068 tr_2070 ','编辑字典类型','dict_type_edit','','',3,'','/dictType/edit','','',1,'',0,2,'',0,0,0,40,'',1,'2023-11-13 15:16:58','2023-04-27 23:22:15'),(2257,2070,3,'tr_2068 tr_2070 ','删除字典类型','dict_type_delete','','',3,'','/dictType/delete','','',1,'',0,2,'',0,0,0,60,'',1,'2023-11-13 15:16:58','2023-04-27 23:22:15'),(2266,2072,3,'tr_2068 tr_2072 ','黑名单列表','/blacklist/list','','',3,'','/blacklist/list','','',1,'',0,2,'',0,0,0,10,'',1,'2023-11-13 15:16:58','2023-04-27 23:29:59'),(2267,2072,3,'tr_2068 tr_2072 ','编辑黑名单策略','/blacklist/edit','','',3,'','/blacklist/edit','','',1,'',0,2,'',0,0,0,20,'',1,'2023-11-13 15:16:58','2023-04-27 23:30:25'),(2268,2072,3,'tr_2068 tr_2072 ','修改策略状态','/blacklist/status','','',3,'','/blacklist/status','','',1,'',0,2,'',0,0,0,30,'',1,'2023-11-13 15:16:58','2023-04-27 23:31:07'),(2269,2072,3,'tr_2068 tr_2072 ','删除策略','/blacklist/delete','','',3,'','/blacklist/delete','','',1,'',0,2,'',0,0,0,40,'',1,'2023-11-13 15:16:58','2023-04-27 23:31:21'),(2294,2067,3,'tr_2068 tr_2067 ','添加/编辑角色','roleEdit','','',3,'','/role/edit','','',1,'',0,2,'',0,0,0,10,'',1,'2023-11-13 15:16:58','2023-08-11 14:52:08'),(2295,2067,3,'tr_2068 tr_2067 ','删除角色','roleDelete','','',3,'','/role/delete','','',1,'',0,2,'',0,0,0,10,'',1,'2023-11-13 15:16:58','2023-08-11 14:52:34'),(2296,2066,3,'tr_2068 tr_2066 ','添加/编辑菜单','menuEdit','','',3,'','/menu/edit','','',1,'',0,2,'',0,0,0,10,'',1,'2023-11-13 15:16:58','2023-08-11 14:53:24'),(2297,2066,3,'tr_2068 tr_2066 ','删除菜单','menuDelete','','',3,'','/menu/delete','','',1,'',0,2,'',0,0,0,10,'',1,'2023-11-13 15:16:58','2023-08-11 14:53:52'),(2435,0,1,'','国标管理','GB','/gb','AppstoreOutlined',1,'/gb/device','','','LAYOUT',2,'',2,2,'',2,2,2,20,'',1,'2025-07-16 11:28:22','2025-07-16 11:28:22'),(2436,2435,2,'tr_2435 ','设备接入','device','device','DatabaseOutlined',2,'','','','/gb/device/index',2,'',2,2,'',2,2,2,10,'',1,'2025-07-16 11:30:33','2025-07-16 11:30:33'),(2437,2435,2,'tr_2435 ','设备管理','Channel','/channel','PartitionOutlined',2,'','','','/gb/channel/index',2,'',2,2,'',2,2,2,20,'',1,'2025-07-20 18:04:42','2025-07-20 18:04:42'),(2438,2435,2,'tr_2435 ','媒体服务管理','mediaserver','/mediaserver','CloudOutlined',2,'','','','/gb/mediaserver/index',2,'',2,2,'',2,2,2,40,'',1,'2025-07-24 23:25:13','2025-07-24 23:25:13'),(2439,2435,2,'tr_2435 ','级联管理','Platform','/platform','ApartmentOutlined',2,'','','','/gb/platform/index',2,'',2,2,'',2,2,2,80,'',1,'2025-07-27 21:19:18','2025-07-27 21:19:18'),(2440,2435,2,'tr_2435 ','拉流代理','Proxy','/proxy','ShareAltOutlined',2,'','','','/gb/proxy/index',2,'',2,2,'',2,2,2,60,'',1,'2025-08-07 14:24:04','2025-08-07 14:24:04'),(2441,2435,2,'tr_2435 ','实时监控','realtime','realtime','PlayCircleOutlined',2,'','','','/gb/realtime/index',2,'',2,2,'',2,2,2,30,'',1,'2025-10-03 11:10:02','2025-10-03 11:10:02'),(2442,2435,2,'tr_2435 ','区域挂载','area','area','ShareAltOutlined',2,'','','','/gb/area/index',2,'',2,2,'',2,2,2,20,'',1,'2025-10-04 08:59:16','2025-10-04 08:59:16'),(2443,2435,2,'tr_2435 ','行政区划管理','platregion','platregion','GatewayOutlined',2,'','','','/gb/platregion/index',2,'',2,2,'',2,2,2,50,'',1,'2025-10-10 11:32:00','2025-10-10 11:32:00'),(2444,2435,2,'tr_2435 ','业务分组管理','platgroup','platgroup','BarsOutlined',2,'','','','/gb/platgroup/index',2,'',2,2,'',2,2,2,60,'',1,'2025-10-11 10:12:24','2025-10-11 10:12:24');
/*!40000 ALTER TABLE `gbsgf_menu` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `gbsgf_role`
--

DROP TABLE IF EXISTS `gbsgf_role`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gbsgf_role` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '角色ID',
  `name` varchar(32) NOT NULL COMMENT '角色名称',
  `key` varchar(128) NOT NULL COMMENT '角色权限字符串',
  `remark` varchar(255) DEFAULT NULL COMMENT '备注',
  `sort` int NOT NULL DEFAULT '0' COMMENT '排序',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '角色状态',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=102 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='角色信息';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `gbsgf_role`
--

LOCK TABLES `gbsgf_role` WRITE;
/*!40000 ALTER TABLE `gbsgf_role` DISABLE KEYS */;
INSERT INTO `gbsgf_role` VALUES (1,'超级管理员','super','超级管理员',0,1,NULL,NULL),(101,'测试角色','123',NULL,1,1,'2025-07-13 21:29:20','2025-07-13 21:29:20');
/*!40000 ALTER TABLE `gbsgf_role` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `gbsgf_role_casbin`
--

DROP TABLE IF EXISTS `gbsgf_role_casbin`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gbsgf_role_casbin` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `p_type` varchar(64) DEFAULT NULL,
  `v0` varchar(256) DEFAULT NULL,
  `v1` varchar(256) DEFAULT NULL,
  `v2` varchar(256) DEFAULT NULL,
  `v3` varchar(256) DEFAULT NULL,
  `v4` varchar(256) DEFAULT NULL,
  `v5` varchar(256) DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='casbin权限表';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `gbsgf_role_casbin`
--

LOCK TABLES `gbsgf_role_casbin` WRITE;
/*!40000 ALTER TABLE `gbsgf_role_casbin` DISABLE KEYS */;
/*!40000 ALTER TABLE `gbsgf_role_casbin` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `gbsgf_role_menu`
--

DROP TABLE IF EXISTS `gbsgf_role_menu`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gbsgf_role_menu` (
  `role_id` bigint NOT NULL COMMENT '角色ID',
  `menu_id` bigint NOT NULL COMMENT '菜单ID',
  PRIMARY KEY (`role_id`,`menu_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='角色菜单关联';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `gbsgf_role_menu`
--

LOCK TABLES `gbsgf_role_menu` WRITE;
/*!40000 ALTER TABLE `gbsgf_role_menu` DISABLE KEYS */;
/*!40000 ALTER TABLE `gbsgf_role_menu` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `gbsgf_user`
--

DROP TABLE IF EXISTS `gbsgf_user`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `gbsgf_user` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '用户ID',
  `role_id` bigint DEFAULT '10' COMMENT '角色ID',
  `real_name` varchar(32) DEFAULT '' COMMENT '真实姓名',
  `username` varchar(20) NOT NULL DEFAULT '' COMMENT '帐号',
  `password_hash` char(32) NOT NULL DEFAULT '' COMMENT '密码',
  `salt` char(16) NOT NULL COMMENT '密码盐',
  `avatar` char(150) DEFAULT '' COMMENT '头像',
  `sex` tinyint(1) DEFAULT '1' COMMENT '性别',
  `email` varchar(60) DEFAULT '' COMMENT '邮箱',
  `mobile` varchar(20) DEFAULT '' COMMENT '手机号码',
  `birthday` date DEFAULT NULL COMMENT '生日',
  `address` varchar(100) DEFAULT '' COMMENT '联系地址',
  `status` tinyint(1) DEFAULT '1' COMMENT '状态',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=10 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户表';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `gbsgf_user`
--

LOCK TABLES `gbsgf_user` WRITE;
/*!40000 ALTER TABLE `gbsgf_user` DISABLE KEYS */;
INSERT INTO `gbsgf_user` VALUES (1,1,'超级管理员','admin','a7c588fffeb2c1d99b29879d7fe97c78','6541561','avatar',1,'email','mobile',NULL,'address',1,'2021-02-12 17:59:45','2024-08-27 19:02:49');
/*!40000 ALTER TABLE `gbsgf_user` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `media_server`
--

DROP TABLE IF EXISTS `media_server`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `media_server` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `server_id` varchar(255) NOT NULL,
  `ip` varchar(50) DEFAULT NULL,
  `hook_ip` varchar(50) DEFAULT NULL,
  `sdp_ip` varchar(50) DEFAULT NULL,
  `stream_ip` varchar(50) DEFAULT NULL,
  `ports` varchar(255) NOT NULL DEFAULT '{}',
  `auto_config` tinyint(1) DEFAULT '0',
  `secret` varchar(50) DEFAULT NULL,
  `type` varchar(50) DEFAULT 'zlm',
  `rtp_enable` tinyint(1) DEFAULT '0',
  `rtpport_range` varchar(50) DEFAULT NULL,
  `send_rtpport_range` varchar(50) DEFAULT NULL,
  `record_assist_port` int DEFAULT NULL,
  `create_time` varchar(50) DEFAULT NULL,
  `update_time` varchar(50) DEFAULT NULL,
  `hook_alive_interval` int DEFAULT NULL,
  `record_path` varchar(255) DEFAULT NULL,
  `record_day` int DEFAULT '7',
  `transcode_suffix` varchar(255) DEFAULT NULL,
  `media_servercol` varchar(45) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `server_id_UNIQUE` (`server_id`),
  UNIQUE KEY `id_UNIQUE` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `media_server`
--

LOCK TABLES `media_server` WRITE;
/*!40000 ALTER TABLE `media_server` DISABLE KEYS */;
INSERT INTO `media_server` VALUES (1,'123','127.0.0.1','127.0.0.1','127.0.0.1','127.0.0.1','{\"http\":9092,\"https\":443,\"rtmp\":1935,\"flv\":7001,\"flvs\":7002,\"ws_flv\":7003,\"ws_flvs\":7004,\"rtmps\":1936,\"rtpporxy\":5060,\"rtsp\":554,\"rtsps\":322}',0,'MmpHATlYoC7SKIAxXYugkcpyTgHuM8qi','zlm',1,'111-112','111-112',1,'2025-07-24 23:26:32','2025-08-25 09:16:31',2,'',7,'',NULL),(2,'I1s9zWL5rTVnImkz','192.168.1.250','192.168.1.250','192.168.1.250','192.168.1.250','{\"http\":9092,\"https\":0,\"rtmp\":0,\"flv\":0,\"flvs\":0,\"ws_flv\":0,\"ws_flvs\":0,\"rtmps\":0,\"rtpporxy\":0,\"rtsp\":0,\"rtsps\":0}',0,'MmpHATlYoC7SKIAxXYugkcpyTgHuM8qi','zlm',0,'1000-10000','1000-10000',1,'2025-08-25 09:18:14','2025-08-28 18:13:03',5,'',7,'',NULL);
/*!40000 ALTER TABLE `media_server` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `plat_channel`
--

DROP TABLE IF EXISTS `plat_channel`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `plat_channel` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `channel_id` bigint NOT NULL,
  `custom_device_id` varchar(50) DEFAULT NULL,
  `custom_name` varchar(255) DEFAULT NULL,
  `custom_manufacturer` varchar(50) DEFAULT NULL,
  `custom_model` varchar(50) DEFAULT NULL,
  `custom_owner` varchar(50) DEFAULT NULL,
  `custom_civil_code` varchar(50) DEFAULT NULL,
  `custom_block` varchar(50) DEFAULT NULL,
  `custom_address` varchar(50) DEFAULT NULL,
  `custom_parental` int DEFAULT NULL,
  `custom_parent_id` varchar(50) DEFAULT NULL,
  `custom_safety_way` int DEFAULT NULL,
  `custom_register_way` int DEFAULT NULL,
  `custom_secrecy` int DEFAULT NULL,
  `custom_status` varchar(50) DEFAULT NULL,
  `custom_longitude` double DEFAULT NULL,
  `custom_latitude` double DEFAULT NULL,
  `custom_ptz_type` int DEFAULT NULL,
  `group_id` int DEFAULT NULL,
  `region_id` int DEFAULT NULL,
  `sort_idx` int DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `plat_channel`
--

LOCK TABLES `plat_channel` WRITE;
/*!40000 ALTER TABLE `plat_channel` DISABLE KEYS */;
INSERT INTO `plat_channel` VALUES (5,13,NULL,'HappytimeChannel1','Happytimesoft','IPC','Owner','3402000000','','Address',0,'34020000001110000002',0,1,0,'ON',0,0,0,5,NULL,0),(6,14,NULL,'海康通道测试','','','','3203','','',0,'',0,0,0,'',0,0,0,5,NULL,0);
/*!40000 ALTER TABLE `plat_channel` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `plat_group`
--

DROP TABLE IF EXISTS `plat_group`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `plat_group` (
  `id` int NOT NULL AUTO_INCREMENT,
  `parent_id` int NOT NULL DEFAULT '-1',
  `name` varchar(255) NOT NULL,
  `code` varchar(20) NOT NULL,
  `sort_idx` int DEFAULT NULL,
  `group_type` int NOT NULL DEFAULT '1',
  `business_group_id` int DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `plat_group`
--

LOCK TABLES `plat_group` WRITE;
/*!40000 ALTER TABLE `plat_group` DISABLE KEYS */;
INSERT INTO `plat_group` VALUES (4,-1,'业务分组','11010101002157000001',0,1,-1),(5,4,'虚拟组织','11010101002167000001',0,2,4);
/*!40000 ALTER TABLE `plat_group` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `plat_region`
--

DROP TABLE IF EXISTS `plat_region`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `plat_region` (
  `id` int NOT NULL AUTO_INCREMENT,
  `parent_id` int DEFAULT NULL,
  `name` varchar(255) DEFAULT NULL,
  `code` varchar(8) DEFAULT NULL,
  `sort_idx` int DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `plat_region`
--

LOCK TABLES `plat_region` WRITE;
/*!40000 ALTER TABLE `plat_region` DISABLE KEYS */;
INSERT INTO `plat_region` VALUES (1,-1,'北京市','11',0),(2,-1,'天津市','12',0),(3,1,'市辖区','1101',0),(4,2,'市辖区','1201',0);
/*!40000 ALTER TABLE `plat_region` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `stream_proxys`
--

DROP TABLE IF EXISTS `stream_proxys`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `stream_proxys` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `gb_id` varchar(50) NOT NULL,
  `app` varchar(50) NOT NULL DEFAULT '',
  `stream` varchar(50) NOT NULL DEFAULT '',
  `media_server_id` varchar(255) NOT NULL DEFAULT '',
  `url` varchar(255) NOT NULL DEFAULT '',
  `timeout_sec` int NOT NULL DEFAULT '0',
  `rtp_type` varchar(10) DEFAULT 'UDP',
  `enabled_audio` tinyint DEFAULT '0',
  `auto_close` tinyint DEFAULT '1',
  `create_time` varchar(50) DEFAULT NULL,
  `update_time` varchar(50) DEFAULT NULL,
  `stream_key` varchar(255) DEFAULT NULL,
  `enabled` tinyint DEFAULT '1',
  PRIMARY KEY (`id`),
  UNIQUE KEY `id` (`id`),
  UNIQUE KEY `uk_stream_proxy_app_stream` (`app`,`stream`),
  UNIQUE KEY `gb_id_UNIQUE` (`gb_id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `stream_proxys`
--

LOCK TABLES `stream_proxys` WRITE;
/*!40000 ALTER TABLE `stream_proxys` DISABLE KEYS */;
INSERT INTO `stream_proxys` VALUES (1,'12345678901234567890','proxy','123','123','rtsp://admin:benqio12345@192.168.1.217:554/Streaming/Channels/1',5,'UDP',0,1,'2025-08-07 14:31:56','2025-08-07 14:31:56','__defaultVhost__/proxy/123',1);
/*!40000 ALTER TABLE `stream_proxys` ENABLE KEYS */;
UNLOCK TABLES;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2025-10-13 13:55:45
