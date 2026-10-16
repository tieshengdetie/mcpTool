package aliyunOss

import (
	"DreamSyncTool/global"
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// UploadConfig 包含本地上传配置
type UploadConfig struct {
	DestDir           string   // 保存路径
	MaxSize           int64    // 最大文件大小（字节）
	AllowedExtensions []string // 允许的文件扩展名白名单 (e.g., []string{".jpg", ".png", ".pdf"})，nil 或空切片表示不限制
	FilenameGenerator func(originalFilename string) string
}

var UploadDir = "Uploads"

// OSSConfig 包含OSS上传配置
type OSSConfig struct {
	Endpoint          string   // OSS Endpoint
	AccessKeyID       string   // 访问密钥ID
	AccessKeySecret   string   // 访问密钥Secret
	BucketName        string   // Bucket名称
	ObjectPrefix      string   // OSS对象前缀
	AllowedExtensions []string // 允许的文件扩展名白名单 (e.g., []string{".jpg", ".png", ".pdf"})，nil 或空切片表示不限制
	FilenameGenerator func(originalFilename string) string
}

// UploadResult 包含上传结果的基本信息
type UploadResult struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	OriginalFilename string `json:"originalFilename"`
	Filename         string `json:"filename"`           // 本地或OSS存储的文件名
	FilePath         string `json:"filePath,omitempty"` // 本地保存的完整路径
	LocalURL         string `json:"localUrl,omitempty"`
	OSSObjectKey     string `json:"ossObjectKey,omitempty"`
	OSSURL           string `json:"ossUrl,omitempty"`
	Size             int64  `json:"size,omitempty"` // 文件大小
}

// MultiUploadResult 包含多个文件上传结果的响应
type MultiUploadResult struct {
	Success      bool            `json:"success"`
	Message      string          `json:"message"`
	Results      []*UploadResult `json:"results"`
	Total        int             `json:"total"`
	SuccessCount int             `json:"successCount"`
	FailureCount int             `json:"failureCount"`
}

// DefaultFilenameGenerator 默认文件名生成器 (时间戳 + 原始文件名)
func DefaultFilenameGenerator(originalFilename string) string {
	ext := filepath.Ext(originalFilename)
	base := originalFilename[:len(originalFilename)-len(ext)]
	timestamp := time.Now().Format("20060102_150405_") + fmt.Sprintf("%d", time.Now().UnixNano()%1e6)
	return fmt.Sprintf("%s%s%s", timestamp, base, ext)
}

// // UUID 文件名生成器示例 (需要导入 github.com/google/uuid)

func UUIDFilenameGenerator(originalFilename string) string {
	uniqueID := uuid.New().String()
	fileExt := filepath.Ext(originalFilename)
	return uniqueID + fileExt
}

// isAllowedExtension 检查文件扩展名是否在允许的白名单中
// extensions: 允许的扩展名列表 (应为小写，包含点号，如 ".jpg", ".png")
// filename: 需要检查的文件名
// 返回值: true表示允许，false表示不允许
// 注意：如果 allowedExtensions 为 nil 或空切片，则视为允许所有文件类型。
func isAllowedExtension(allowedExtensions []string, filename string) bool {
	// 如果白名单为空，表示不限制，允许所有类型
	if allowedExtensions == nil || len(allowedExtensions) == 0 {
		return true
	}

	ext := strings.ToLower(filepath.Ext(filename))
	for _, allowedExt := range allowedExtensions {
		if strings.ToLower(allowedExt) == ext {
			return true
		}
	}
	return false
}

// UploadFile 上传单个文件到本地
func UploadFile(fileHeader *multipart.FileHeader, config UploadConfig) *UploadResult {
	result := &UploadResult{
		Success: false,
		Message: "",
	}

	// 检查文件扩展名 (如果配置了白名单)
	if !isAllowedExtension(config.AllowedExtensions, fileHeader.Filename) {
		result.Message = fmt.Sprintf("不允许上传此类型的文件 (.%s)，仅允许: %v", strings.TrimPrefix(filepath.Ext(fileHeader.Filename), "."), config.AllowedExtensions)
		return result
	}

	// 打开上传的文件
	file, err := fileHeader.Open()
	if err != nil {
		result.Message = fmt.Sprintf("打开文件失败: %v", err)
		return result
	}
	defer file.Close()

	// 检查文件大小
	if fileHeader.Size > config.MaxSize {
		result.Message = fmt.Sprintf("文件大小超过限制 (%d MB)", config.MaxSize>>20)
		return result
	}

	// 生成安全的文件名
	safeFilename := config.FilenameGenerator(fileHeader.Filename)
	//destPath := filepath.Join(config.DestDir, safeFilename)
	destPath := fmt.Sprintf("%s/%s", config.DestDir, safeFilename)
	// 创建目标目录
	if err := os.MkdirAll(config.DestDir, os.ModePerm); err != nil {
		result.Message = fmt.Sprintf("创建目录失败: %v", err)
		return result
	}

	// 创建目标文件
	out, err := os.Create(destPath)
	if err != nil {
		result.Message = fmt.Sprintf("创建目标文件失败: %v", err)
		return result
	}
	defer out.Close()

	// 复制文件内容
	_, err = io.Copy(out, file)
	if err != nil {
		result.Message = fmt.Sprintf("保存文件内容失败: %v", err)
		return result
	}
	serviceURl := fmt.Sprintf("https://%s:%s", "", "")
	filePath := filepath.Clean(destPath)
	// 设置成功结果
	result.Success = true
	result.Message = "文件上传成功"
	result.OriginalFilename = fileHeader.Filename
	result.Filename = safeFilename
	result.FilePath = filePath
	result.LocalURL = serviceURl + "/" + getSubPathAfterUploads(filePath)
	result.Size = fileHeader.Size

	return result
}
func getSubPathAfterUploads(fullPath string) string {
	// 统一将反斜杠替换为正斜杠，便于处理
	path := strings.ReplaceAll(fullPath, "\\", "/")

	// 按 "/" 分割路径
	parts := strings.Split(path, "/")

	// 查找 "Uploads" 所在的位置
	for i, part := range parts {
		if part == UploadDir && i < len(parts)-1 {
			// 从 Uploads 之后的部分开始拼接
			return UploadDir + "/" + strings.Join(parts[i+1:], "/")
		}
	}

	return "" // 如果没有找到 Uploads
}

// UploadMultipleFilesToLocal 批量将多个文件保存到本地
func UploadMultipleFilesToLocal(files []*multipart.FileHeader, config UploadConfig) *MultiUploadResult {
	result := &MultiUploadResult{
		Success:      true,
		Message:      "所有文件本地保存完成",
		Results:      make([]*UploadResult, 0, len(files)),
		Total:        len(files),
		SuccessCount: 0,
		FailureCount: 0,
	}

	if len(files) == 0 {
		result.Message = "未提供任何文件"
		result.Success = false
		return result
	}

	for _, fileHeader := range files {
		singleResult := UploadFile(fileHeader, config) // 复用单文件上传逻辑
		result.Results = append(result.Results, singleResult)

		if singleResult.Success {
			result.SuccessCount++
		} else {
			result.FailureCount++
			result.Success = false // 只要有一个失败，整体 Success 就是 false
		}
	}

	// 更新最终消息
	if result.FailureCount > 0 && result.SuccessCount > 0 {
		result.Message = fmt.Sprintf("部分文件本地保存成功 (%d/%d)", result.SuccessCount, result.Total)
	} else if result.FailureCount > 0 {
		result.Message = fmt.Sprintf("所有文件本地保存失败 (%d 个文件)", result.Total)
		result.Success = false
	} else {
		result.Message = fmt.Sprintf("所有文件本地保存成功 (%d 个文件)", result.Total)
	}

	return result
}

// UploadFileToOSS 上传单个本地文件到 OSS
func UploadFileToOSS(localFilePath string, config OSSConfig) *UploadResult {
	result := &UploadResult{
		Success: false,
		Message: "",
	}

	client, err := oss.New(config.Endpoint, config.AccessKeyID, config.AccessKeySecret)
	if err != nil {
		result.Message = fmt.Sprintf("创建OSS客户端失败: %v", err)
		return result
	}

	bucket, err := client.Bucket(config.BucketName)
	if err != nil {
		result.Message = fmt.Sprintf("获取Bucket失败: %v", err)
		return result
	}
	filename := filepath.Base(localFilePath)
	objectKey := fmt.Sprintf("%s/%s", config.ObjectPrefix, filename)
	err = bucket.PutObjectFromFile(objectKey, localFilePath)
	if err != nil {
		result.Message = fmt.Sprintf("上传文件至OSS失败: %v", err)
		return result
	}

	// 构建OSS访问URL (需要确保Bucket是公共读或有权限访问)
	// 注意：实际URL可能需要根据你的Bucket配置和CDN设置调整
	objectURL := fmt.Sprintf("https://%s.%s/%s", config.BucketName, config.Endpoint, objectKey)

	result.Filename = filename
	result.Success = true
	result.Message = "文件成功上传至OSS"
	result.OSSObjectKey = objectKey
	result.OSSURL = objectURL

	return result
}

// UploadFileToOSSDirectStream 上传单个文件流到 OSS (直接上传)
func UploadFileToOSSDirectStream(reader io.Reader, objectKey string, size int64, config OSSConfig, originalFilename string) *UploadResult {
	result := &UploadResult{
		Success: false,
		Message: "",
	}

	// 检查文件扩展名 (如果配置了白名单)
	if !isAllowedExtension(config.AllowedExtensions, originalFilename) {
		result.Message = fmt.Sprintf("不允许上传此类型的文件 (.%s)，仅允许: %v", strings.TrimPrefix(filepath.Ext(originalFilename), "."), config.AllowedExtensions)
		return result
	}

	client, err := oss.New(config.Endpoint, config.AccessKeyID, config.AccessKeySecret)
	if err != nil {
		result.Message = fmt.Sprintf("创建OSS客户端失败: %v", err)
		return result
	}

	bucket, err := client.Bucket(config.BucketName)
	if err != nil {
		result.Message = fmt.Sprintf("获取Bucket失败: %v", err)
		return result
	}

	// 使用 PutObject 上传流
	err = bucket.PutObject(objectKey, reader, oss.ContentLength(size))
	if err != nil {
		result.Message = fmt.Sprintf("流式上传文件至OSS失败: %v", err)
		return result
	}

	objectURL := fmt.Sprintf("https://%s.%s/%s", config.BucketName, config.Endpoint, objectKey)

	result.Success = true
	result.Message = "文件成功上传至OSS"
	result.OSSObjectKey = objectKey
	result.OSSURL = objectURL

	return result
}

// UploadMultipleFilesToOSSDirectStream 批量将多个文件流式上传到 OSS
func UploadMultipleFilesToOSSDirectStream(files []*multipart.FileHeader, config OSSConfig) *MultiUploadResult {
	result := &MultiUploadResult{
		Success:      true,
		Message:      "所有文件上传完成",
		Results:      make([]*UploadResult, 0, len(files)),
		Total:        len(files),
		SuccessCount: 0,
		FailureCount: 0,
	}

	if len(files) == 0 {
		result.Message = "未提供任何文件"
		result.Success = false
		return result
	}

	client, err := oss.New(config.Endpoint, config.AccessKeyID, config.AccessKeySecret)
	if err != nil {
		result.Message = fmt.Sprintf("创建OSS客户端失败: %v", err)
		result.Success = false
		return result
	}

	_, err = client.Bucket(config.BucketName)
	if err != nil {
		result.Message = fmt.Sprintf("获取Bucket失败: %v", err)
		result.Success = false
		return result
	}

	for _, fileHeader := range files {
		singleResult := &UploadResult{
			Success:          false,
			Message:          "",
			OriginalFilename: fileHeader.Filename,
			Size:             fileHeader.Size,
		}

		// 检查文件扩展名 (如果配置了白名单)
		if !isAllowedExtension(config.AllowedExtensions, fileHeader.Filename) {
			singleResult.Message = fmt.Sprintf("不允许上传此类型的文件 (.%s)，仅允许: %v", strings.TrimPrefix(filepath.Ext(fileHeader.Filename), "."), config.AllowedExtensions)
			result.Results = append(result.Results, singleResult)
			result.FailureCount++
			result.Success = false
			continue
		}

		// 打开文件流
		file, err := fileHeader.Open()
		if err != nil {
			singleResult.Message = fmt.Sprintf("打开文件流失败: %v", err)
			result.Results = append(result.Results, singleResult)
			result.FailureCount++
			result.Success = false
			continue
		}
		// 关闭文件流 (非常重要)
		defer file.Close()

		// 生成OSS Object Key
		objectKey := config.ObjectPrefix + "/" + config.FilenameGenerator(fileHeader.Filename)

		// 执行流式上传
		ossResult := UploadFileToOSSDirectStream(file, objectKey, fileHeader.Size, config, fileHeader.Filename)
		// 将 ossResult 的字段复制到 singleResult
		singleResult.Success = ossResult.Success
		singleResult.Message = ossResult.Message
		singleResult.Filename = filepath.Base(objectKey) // 使用生成的文件名
		singleResult.OSSObjectKey = ossResult.OSSObjectKey
		singleResult.OSSURL = ossResult.OSSURL

		result.Results = append(result.Results, singleResult)

		if singleResult.Success {
			result.SuccessCount++
		} else {
			result.FailureCount++
			result.Success = false
		}
	}

	// 更新最终消息
	if result.FailureCount > 0 && result.SuccessCount > 0 {
		result.Message = fmt.Sprintf("部分文件上传成功 (%d/%d)", result.SuccessCount, result.Total)
	} else if result.FailureCount > 0 {
		result.Message = fmt.Sprintf("所有文件上传失败 (%d 个文件)", result.Total)
		result.Success = false
	} else {
		result.Message = fmt.Sprintf("所有文件上传成功 (%d 个文件)", result.Total)
	}

	return result
}

// UploadMultipleFilesToLocalAndOSS 先将多个文件保存到本地，再批量上传到 OSS
// 返回 OSS 上传的结果，包含从本地上传的详细信息
func UploadMultipleFilesToLocalAndOSS(files []*multipart.FileHeader, localConfig UploadConfig, ossConfig OSSConfig) *MultiUploadResult {
	result := &MultiUploadResult{
		Success:      true,
		Message:      "所有文件上传到OSS完成",
		Results:      make([]*UploadResult, 0, len(files)),
		Total:        len(files),
		SuccessCount: 0,
		FailureCount: 0,
	}

	if len(files) == 0 {
		result.Message = "未提供任何文件"
		result.Success = false
		return result
	}

	// Step 1: 批量本地保存
	localResults := UploadMultipleFilesToLocal(files, localConfig)
	if !localResults.Success {
		result.Message = "文件本地保存阶段失败: " + localResults.Message
		result.Success = false
		result.FailureCount = localResults.Total
		// 即使本地失败，也要返回一个包含失败信息的结构
		result.Results = localResults.Results
		return result
	}

	// Step 2: 准备上传到 OSS 的参数
	var localPaths []string
	var ossObjectKeys []string
	var originalFilenames []string
	var sizes []int64

	for _, res := range localResults.Results {
		if res.Success {
			// 再次检查OSS配置的白名单 (虽然本地保存时可能已检查，但这里为了逻辑独立，可以检查OSS的白名单)
			if !isAllowedExtension(ossConfig.AllowedExtensions, res.OriginalFilename) {
				result.Results = append(result.Results, &UploadResult{
					Success:          false,
					Message:          fmt.Sprintf("不允许上传此类型的文件 (.%s)，仅允许: %v", strings.TrimPrefix(filepath.Ext(res.OriginalFilename), "."), ossConfig.AllowedExtensions),
					OriginalFilename: res.OriginalFilename,
					Filename:         res.Filename,
					FilePath:         res.FilePath,
					Size:             res.Size,
				})
				result.FailureCount++
				result.Success = false
				continue
			}
			localPaths = append(localPaths, res.FilePath)

			//objectKey := filepath.Join(ossConfig.ObjectPrefix, res.Filename)
			objectKey := fmt.Sprintf("%s/%s", ossConfig.ObjectPrefix, res.Filename)
			ossObjectKeys = append(ossObjectKeys, objectKey)
			originalFilenames = append(originalFilenames, res.OriginalFilename)
			sizes = append(sizes, res.Size)
		}
	}

	if len(localPaths) == 0 {
		result.Message = "没有文件需要上传到 OSS (本地保存均失败或类型不符合)"
		result.Success = false
		// 结果已经在上面的循环中添加
		return result
	}

	// Step 3: 批量上传到 OSS (使用本地文件)
	client, err := oss.New(ossConfig.Endpoint, ossConfig.AccessKeyID, ossConfig.AccessKeySecret)
	if err != nil {
		result.Message = fmt.Sprintf("创建OSS客户端失败: %v", err)
		result.Success = false
		for i, localPath := range localPaths {
			result.Results = append(result.Results, &UploadResult{
				Success:          false,
				Message:          "OSS客户端创建失败",
				OriginalFilename: originalFilenames[i],
				Filename:         filepath.Base(localPath),
				FilePath:         localPath,
				Size:             sizes[i],
			})
		}
		result.FailureCount = len(localPaths)
		return result
	}

	_, err = client.Bucket(ossConfig.BucketName)
	if err != nil {
		result.Message = fmt.Sprintf("获取Bucket失败: %v", err)
		result.Success = false
		for i, localPath := range localPaths {
			result.Results = append(result.Results, &UploadResult{
				Success:          false,
				Message:          "获取Bucket失败",
				OriginalFilename: originalFilenames[i],
				Filename:         filepath.Base(localPath),
				FilePath:         localPath,
				Size:             sizes[i],
			})
		}
		result.FailureCount = len(localPaths)
		return result
	}

	// 逐个上传
	for i, localPath := range localPaths {
		//objectKey := ossObjectKeys[i]
		originalFilename := originalFilenames[i]
		size := sizes[i]

		// 执行上传
		ossResult := UploadFileToOSS(localPath, ossConfig)

		// 组合结果
		combinedResult := &UploadResult{
			Success:          ossResult.Success,
			Message:          ossResult.Message,
			OriginalFilename: originalFilename,
			Filename:         filepath.Base(localPath),
			FilePath:         localPath,
			OSSObjectKey:     ossResult.OSSObjectKey,
			OSSURL:           ossResult.OSSURL,
			Size:             size,
		}

		result.Results = append(result.Results, combinedResult)

		if ossResult.Success {
			result.SuccessCount++
		} else {
			result.FailureCount++
			result.Success = false
		}
	}

	// 更新最终消息
	if result.FailureCount > 0 && result.SuccessCount > 0 {
		result.Message = fmt.Sprintf("部分文件上传到OSS成功 (%d/%d)", result.SuccessCount, result.Total)
	} else if result.FailureCount > 0 {
		result.Message = fmt.Sprintf("所有文件上传到OSS失败 (%d 个文件)", result.Total)
		result.Success = false
	} else {
		result.Message = fmt.Sprintf("所有文件成功上传到OSS (%d 个文件)", result.Total)
	}

	return result
}

func GetUploadConfig() UploadConfig {
	return UploadConfig{
		DestDir:           GetUploadDir(UploadDir),
		MaxSize:           10 << 20, // 10MB
		AllowedExtensions: nil,      // nil 表示不限制
		// AllowedExtensions: []string{}, // 空切片也表示不限制
		FilenameGenerator: UUIDFilenameGenerator,
	}
}

func GetOSSConfig(uploadDir string) OSSConfig {
	aliYunOssConfig := global.ServerConfig.AliYunOss
	return OSSConfig{
		Endpoint:        aliYunOssConfig.Endpoint, // e.g., "https://oss-cn-beijing.aliyuncs.com"
		AccessKeyID:     aliYunOssConfig.AccessKeyId,
		AccessKeySecret: aliYunOssConfig.AccessKeySecret,
		BucketName:      aliYunOssConfig.BucketName,
		ObjectPrefix:    uploadDir,
		// AllowedExtensions: []string{".jpg", ".jpeg", ".png", ".pdf"}, // 设置OSS上传的白名单
		AllowedExtensions: nil, // 不限制OSS上传类型
		FilenameGenerator: UUIDFilenameGenerator,
	}
}

func GetUploadDir(uploadDir string) string {
	userHomePath, _ := Home()

	rootPath := userHomePath + string(filepath.Separator) + "AppData" + string(filepath.Separator) + "Local" + string(filepath.Separator) + "AiLearnTest" + string(filepath.Separator) + uploadDir

	return rootPath
}
func Home() (string, error) {
	user, err := user.Current()
	if nil == err {
		return user.HomeDir, nil
	}

	// cross compile support

	if "windows" == runtime.GOOS {
		return homeWindows()
	}

	// Unix-like system, so just assume Unix
	return homeUnix()
}
func homeUnix() (string, error) {
	// First prefer the HOME environmental variable
	if home := os.Getenv("HOME"); home != "" {
		return home, nil
	}

	// If that fails, try the shell
	var stdout bytes.Buffer
	cmd := exec.Command("sh", "-c", "eval echo ~$USER")
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return "", err
	}

	result := strings.TrimSpace(stdout.String())
	if result == "" {
		return "", errors.New("blank output when reading home directory")
	}

	return result, nil
}
func homeWindows() (string, error) {
	home := os.Getenv("USERPROFILE")
	if home == "" {
		drive := os.Getenv("HOMEDRIVE")
		path := os.Getenv("HOMEPATH")
		home = drive + path
	}
	if home == "" {
		return "", errors.New("HOMEDRIVE, HOMEPATH, and USERPROFILE are blank")
	}

	return home, nil
}
