package blog

import (
	"context"
	"errors"
	"path"
	"strings"

	"txing-ai/internal/vo"
)

// 图片库：列出 COS 中已上传的图片，供文章复用（避免重复上传）。
// 只允许列图片目录，避免把整个桶（含视频、备份文件）暴露到后台。

var allowedMediaPrefixes = map[string]bool{
	"blog/":  true, // 编辑器插图
	"media/": true, // 封面/站点图片
	"image/": true, // 通用图片上传
}

var allowedImageExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
	".webp": true, ".svg": true, ".avif": true, ".bmp": true,
}

// ListMedia 分页列出图片（按前缀），返回现签 URL 供直接预览。
func (s *Service) ListMedia(ctx context.Context, prefix, marker string, limit int) (*vo.BlogMediaPageVO, error) {
	if s.cos == nil {
		return nil, errors.New("对象存储未配置")
	}
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		prefix = "blog/"
	}
	if !allowedMediaPrefixes[prefix] {
		return nil, errors.New("不支持的图片目录")
	}
	if limit <= 0 || limit > 96 {
		limit = 48
	}

	items := make([]vo.BlogMediaItemVO, 0, limit)
	next := strings.TrimSpace(marker)
	// 列表里可能混有非图片对象，最多多扫几页凑够一页
	for scanned := 0; scanned < 4; scanned++ {
		batch, nextMarker, err := s.cos.ListObjects(ctx, prefix, next, 100)
		if err != nil {
			return nil, err
		}
		for _, obj := range batch {
			name := path.Base(obj.Key)
			if !allowedImageExts[strings.ToLower(path.Ext(name))] {
				continue
			}
			url, err := s.cos.GenerateDownloadPresignedURL(obj.Key)
			if err != nil || url == "" {
				continue
			}
			items = append(items, vo.BlogMediaItemVO{
				Key:          obj.Key,
				Name:         name,
				URL:          url,
				Size:         obj.Size,
				LastModified: obj.LastModified,
			})
			if len(items) >= limit {
				break
			}
		}
		next = nextMarker
		if len(items) >= limit || next == "" {
			break
		}
	}

	return &vo.BlogMediaPageVO{Items: items, NextMarker: next, HasMore: next != ""}, nil
}
