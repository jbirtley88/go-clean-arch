--
-- Table structure for table `article_like`
--

DROP TABLE IF EXISTS `article_like`;
CREATE TABLE `article_like` (
  `id`         int(11)  NOT NULL AUTO_INCREMENT,
  `article_id` int(11)  NOT NULL,
  `created_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COLLATE=utf8_unicode_ci;
