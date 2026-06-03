CREATE TABLE IF NOT EXISTS `article_like` (
  `id`         INT(11)  NOT NULL AUTO_INCREMENT,
  `article_id` INT(11)  NOT NULL,
  `created_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_article_like_article_id` (`article_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COLLATE=utf8_unicode_ci;
