package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"txing-ai/internal/global/logging/log"

	"go.uber.org/zap"
)

// 允许操作的目录列表（与工具描述约定一致：仅允许 runtime 目录下的文件）
// 覆盖 runtime/temp、runtime/temp_files（markdown_save / markdown_to_pdf 保存目录）等
var allowedDirectories = []string{
	"runtime",
}

// deniedRuntimePaths 禁止文件工具读写的敏感路径（相对 runtime 目录）
// 避免 LLM 误读/篡改服务配置与日志
var deniedRuntimePaths = []string{
	"config.yaml",
	"mcp_config.json",
	"log",
}

// resolveRealPath 解析路径中的符号链接（对不存在的路径解析深度最深的已存在祖先目录）
func resolveRealPath(absPath string) string {
	cur := filepath.Clean(absPath)
	suffix := ""
	for {
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			if suffix == "" {
				return resolved
			}
			return filepath.Join(resolved, suffix)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return absPath
		}
		suffix = filepath.Join(filepath.Base(cur), suffix)
		cur = parent
	}
}

// isDeniedRuntimePath 判断相对于 runtime 目录的路径是否属于敏感禁止路径
func isDeniedRuntimePath(rel string) bool {
	rel = filepath.ToSlash(filepath.Clean(rel))
	for _, denied := range deniedRuntimePaths {
		if rel == denied || strings.HasPrefix(rel, denied+"/") {
			return true
		}
	}
	return false
}

// resolveAllowedPath 校验路径是否在允许目录中，并返回规范化（解析符号链接）后的绝对路径。
// 相对路径（./xxx.pdf、xxx.pdf）会先按当前保存目录（runtime/temp_files/<日期>）解析，
// 再按当前工作目录解析，任一命中允许目录即放行。
func resolveAllowedPath(ctx context.Context, path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("路径为空")
	}

	currentDir, err := os.Getwd()
	if err != nil {
		log.Error("获取当前工作目录失败", zap.Error(err))
		return "", err
	}

	// 候选绝对路径：原样 + 按保存目录解析
	candidates := []string{path}
	if !filepath.IsAbs(path) {
		if savePath := saveDirQuiet(ctx); savePath != "" {
			rel := strings.TrimPrefix(strings.TrimPrefix(path, "./"), `.\`)
			candidates = append(candidates, filepath.Join(savePath, filepath.Clean(rel)))
		}
	}

	for _, dir := range allowedDirectories {
		allowedRoot, err := filepath.Abs(filepath.Join(currentDir, dir))
		if err != nil {
			continue
		}
		realAllowedRoot := resolveRealPath(allowedRoot)
		realRoot := allowedRoot
		if realAllowedRoot != "" {
			realRoot = realAllowedRoot
		}
		for _, c := range candidates {
			absPath, err := filepath.Abs(c)
			if err != nil {
				continue
			}
			// 先解析符号链接，再以真实路径校验是否仍在允许目录内，防止 symlink 逃逸
			realPath := resolveRealPath(absPath)
			rel, rerr := filepath.Rel(realRoot, realPath)
			if rerr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			if rel != "." && isDeniedRuntimePath(rel) {
				continue
			}
			return realPath, nil
		}
	}

	return "", fmt.Errorf("不允许访问该路径或路径属于敏感文件: %s", path)
}

// 检查文件路径是否在允许的目录中
func isPathAllowed(ctx context.Context, path string) bool {
	_, err := resolveAllowedPath(ctx, path)
	return err == nil
}

// 文件读取参数
type fileReadParams struct {
	FilePath string `json:"file_path" jsonschema:"description=要读取的文件路径"`
}

// 读取文件内容
func readFile(ctx context.Context, params *fileReadParams) (string, error) {
	// 检查路径是否允许，并得到规范化后的安全路径
	path, err := resolveAllowedPath(ctx, params.FilePath)
	if err != nil {
		return "", err
	}

	// 检查文件是否存在
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("文件不存在: %s", params.FilePath)
		}
		return "", fmt.Errorf("获取文件信息失败: %v", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("指定路径是目录而非文件: %s", params.FilePath)
	}

	// 读取文件内容（限制最大 10MB，避免超长文件撑爆上下文）
	if info.Size() > 10*1024*1024 {
		return "", fmt.Errorf("文件过大（超过 10MB），无法读取: %s", params.FilePath)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		log.Error("读取文件失败", zap.String("path", path), zap.Error(err))
		return "", fmt.Errorf("读取文件失败: %v", err)
	}

	return string(content), nil
}

// 文件写入参数
type fileWriteParams struct {
	FilePath string `json:"file_path" jsonschema:"description=要写入的文件路径"`
	Content  string `json:"content" jsonschema:"description=要写入的文件内容"`
}

// 写入文件内容
func writeFile(ctx context.Context, params *fileWriteParams) (string, error) {
	// 检查路径是否允许，并得到规范化后的安全路径
	path, err := resolveAllowedPath(ctx, params.FilePath)
	if err != nil {
		return "", err
	}

	// 确保目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Error("创建目录失败", zap.String("dir", dir), zap.Error(err))
		return "", fmt.Errorf("创建目录失败: %v", err)
	}

	// 写入文件
	err = os.WriteFile(path, []byte(params.Content), 0o644)
	if err != nil {
		log.Error("写入文件失败", zap.String("path", path), zap.Error(err))
		return "", fmt.Errorf("写入文件失败: %v", err)
	}

	return fmt.Sprintf("文件已成功写入: %s", params.FilePath), nil
}

// 文件内容替换参数
type fileReplaceParams struct {
	FilePath string `json:"file_path" jsonschema:"description=要替换内容的文件路径"`
	OldText  string `json:"old_text" jsonschema:"description=要替换的文本"`
	NewText  string `json:"new_text" jsonschema:"description=替换后的文本"`
}

// 替换文件内容
func replaceFileContent(ctx context.Context, params *fileReplaceParams) (string, error) {
	// 检查路径是否允许，并得到规范化后的安全路径
	path, err := resolveAllowedPath(ctx, params.FilePath)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(params.OldText) == "" {
		return "", fmt.Errorf("要替换的旧文本不能为空")
	}

	// 检查文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("文件不存在: %s", params.FilePath)
	}

	// 读取文件内容
	content, err := os.ReadFile(path)
	if err != nil {
		log.Error("读取文件失败", zap.String("path", path), zap.Error(err))
		return "", fmt.Errorf("读取文件失败: %v", err)
	}

	// 替换内容
	newContent := strings.Replace(string(content), params.OldText, params.NewText, -1)

	// 写入文件
	err = os.WriteFile(path, []byte(newContent), 0o644)
	if err != nil {
		log.Error("写入文件失败", zap.String("path", path), zap.Error(err))
		return "", fmt.Errorf("写入文件失败: %v", err)
	}

	return fmt.Sprintf("文件内容已成功替换: %s", params.FilePath), nil
}

// 文件列表参数
type fileListParams struct {
	DirPath string `json:"dir_path" jsonschema:"description=要列出文件的目录路径"`
}

// 文件信息结构
type fileInfo struct {
	Name      string `json:"name"`
	IsDir     bool   `json:"is_dir"`
	Size      int64  `json:"size"`
	UpdatedAt string `json:"updated_at"`
}

// 列出目录中的文件
func listFiles(ctx context.Context, params *fileListParams) (string, error) {
	// 检查路径是否允许，并得到规范化后的安全路径
	path, err := resolveAllowedPath(ctx, params.DirPath)
	if err != nil {
		return "", err
	}

	// 检查目录是否存在
	file, err := os.Stat(path)
	if os.IsNotExist(err) {
		return "", fmt.Errorf("目录不存在: %s", params.DirPath)
	}
	if err != nil {
		return "", fmt.Errorf("获取目录信息失败: %v", err)
	}

	// 确保是目录
	if !file.IsDir() {
		return "", fmt.Errorf("指定路径不是目录: %s", params.DirPath)
	}

	// 读取目录内容
	entries, err := os.ReadDir(path)
	if err != nil {
		log.Error("读取目录失败", zap.String("path", params.DirPath), zap.Error(err))
		return "", fmt.Errorf("读取目录失败: %v", err)
	}

	// 构建文件信息列表
	fileInfoList := make([]fileInfo, 0, len(entries))
	for _, entry := range entries {
		info, ierr := entry.Info()
		if ierr != nil {
			continue
		}
		fileInfoList = append(fileInfoList, fileInfo{
			Name:      entry.Name(),
			IsDir:     entry.IsDir(),
			Size:      info.Size(),
			UpdatedAt: info.ModTime().Format("2006-01-02 15:04:05"),
		})
	}

	// 转换为JSON
	result, err := json.MarshalIndent(fileInfoList, "", "  ")
	if err != nil {
		log.Error("转换文件列表为JSON失败", zap.Error(err))
		return "", fmt.Errorf("转换文件列表为JSON失败: %v", err)
	}

	return string(result), nil
}

// 文件删除参数
type fileDeleteParams struct {
	FilePath string `json:"file_path" jsonschema:"description=要删除的文件路径"`
}

// 删除文件
func deleteFile(ctx context.Context, params *fileDeleteParams) (string, error) {
	// 检查路径是否允许，并得到规范化后的安全路径
	path, err := resolveAllowedPath(ctx, params.FilePath)
	if err != nil {
		return "", err
	}

	// 检查文件是否存在
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return "", fmt.Errorf("文件不存在: %s", params.FilePath)
	}
	if err != nil {
		return "", fmt.Errorf("获取文件信息失败: %v", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("不支持删除目录: %s", params.FilePath)
	}

	// 删除文件
	err = os.Remove(path)
	if err != nil {
		log.Error("删除文件失败", zap.String("path", path), zap.Error(err))
		return "", fmt.Errorf("删除文件失败: %v", err)
	}

	return fmt.Sprintf("文件已成功删除: %s", params.FilePath), nil
}
