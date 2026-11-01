-- 博客全文检索索引（AutoMigrate 之后手动执行一次）
-- MySQL ngram 解析器用于中文分词；索引缺失时服务端自动降级为 LIKE 查询。
-- 与 sql/wiki_fulltext.sql 保持同一方案。

ALTER TABLE blog_articles
    ADD FULLTEXT INDEX ft_blog_articles_title_summary_content (title, summary, content_md)
    WITH PARSER ngram;
