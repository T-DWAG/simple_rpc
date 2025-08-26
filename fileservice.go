// 分布式文件服务 - 实际业务示例
// 这是RPC的典型应用场景：远程文件操作
package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// FileService 文件服务
// 核心功能：文件上传、下载、列表、删除
type FileService struct {
	rootDir string // 文件存储根目录
}

// NewFileService 创建文件服务
func NewFileService(rootDir string) *FileService {
	// 确保目录存在
	os.MkdirAll(rootDir, 0755)
	return &FileService{rootDir: rootDir}
}

// UploadRequest 上传请求参数
type UploadRequest struct {
	Filename string `json:"filename"`
	Content  string `json:"content"` // Base64编码的文件内容
}

// Upload 上传文件
func (fs *FileService) Upload(req UploadRequest) (string, error) {
	if req.Filename == "" {
		return "", fmt.Errorf("filename cannot be empty")
	}

	// 解码文件内容
	content, err := base64.StdEncoding.DecodeString(req.Content)
	if err != nil {
		return "", fmt.Errorf("decode file content: %w", err)
	}

	// 构建文件路径（防止路径遍历攻击）
	filename := filepath.Base(req.Filename)
	filePath := filepath.Join(fs.rootDir, filename)

	// 写入文件
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}

	return fmt.Sprintf("File %s uploaded successfully (%d bytes)", filename, len(content)), nil
}

// DownloadRequest 下载请求参数
type DownloadRequest struct {
	Filename string `json:"filename"`
}

// DownloadResponse 下载响应
type DownloadResponse struct {
	Filename string `json:"filename"`
	Content  string `json:"content"` // Base64编码的文件内容
	Size     int64  `json:"size"`
}

// Download 下载文件
func (fs *FileService) Download(req DownloadRequest) (*DownloadResponse, error) {
	if req.Filename == "" {
		return nil, fmt.Errorf("filename cannot be empty")
	}

	// 构建文件路径
	filename := filepath.Base(req.Filename)
	filePath := filepath.Join(fs.rootDir, filename)

	// 读取文件
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	// 编码为Base64
	encoded := base64.StdEncoding.EncodeToString(content)

	return &DownloadResponse{
		Filename: filename,
		Content:  encoded,
		Size:     int64(len(content)),
	}, nil
}

// FileInfo 文件信息
type FileInfo struct {
	Name    string    `json:"name"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mod_time"`
	IsDir   bool      `json:"is_dir"`
}

// List 列出文件
func (fs *FileService) List(params interface{}) ([]FileInfo, error) {
	var files []FileInfo

	err := filepath.Walk(fs.rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过根目录本身
		if path == fs.rootDir {
			return nil
		}


		// 计算相对路径
		relPath, err := filepath.Rel(fs.rootDir, path)
		if err != nil {
			return err
		}

		files = append(files, FileInfo{
			Name:    relPath,
			Size:    info.Size(),
			ModTime: info.ModTime(),
			IsDir:   info.IsDir(),
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walk directory: %w", err)
	}

	return files, nil
}

// DeleteRequest 删除请求参数
type DeleteRequest struct {
	Filename string `json:"filename"`
}

// Delete 删除文件
func (fs *FileService) Delete(req DeleteRequest) (string, error) {
	if req.Filename == "" {
		return "", fmt.Errorf("filename cannot be empty")
	}

	// 构建文件路径
	filename := filepath.Base(req.Filename)
	filePath := filepath.Join(fs.rootDir, filename)

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", fmt.Errorf("file not found: %s", filename)
	}

	// 删除文件
	if err := os.Remove(filePath); err != nil {
		return "", fmt.Errorf("delete file: %w", err)
	}

	return fmt.Sprintf("File %s deleted successfully", filename), nil
}

// Ping 健康检查
func (fs *FileService) Ping(params interface{}) (string, error) {
	return "pong", nil
}