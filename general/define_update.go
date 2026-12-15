/*
File: define_update.go
Author: YJ
Email: yj1516268@outlook.com
Created Time: 2023-09-19 14:30:34

Description: 检查程序更新
*/

package general

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"os"
	"reflect"
	"strings"
	"time"
)

// RequestApi 请求 API ，返回响应数据
//
// 参数：
//   - url: API 地址
//
// 返回：
//   - 响应数据
//   - 错误信息
func RequestApi(url string) ([]byte, error) {
	// 创建一个 HTTP 请求客户端
	client := http.Client{
		Timeout: 10 * time.Second,
	}
	// 创建 GET 请求并设置请求头
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	// 仅对 api.github.com 附加 Token，避免把 Token 发送给其他主机
	if parsedURL, parseErr := neturl.Parse(url); parseErr == nil && strings.EqualFold(parsedURL.Host, "api.github.com") {
		if token := os.Getenv("GITHUB_TOKEN"); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}
	// 发送 HTTP 请求并接收返回值
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	// 释放资源
	defer resp.Body.Close()

	// 检查返回值状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Request failed with status: %s", resp.Status)
	}

	// 读取并解析响应数据
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read response body: %v", err)
	}

	return body, nil
}

// GetLatestSourceTag 解析 API 响应数据，获取源代码的最新 Tag
//
//   - 该函数解析的是 https://api.github.com/repos/{OWNER}/{REPO}/tags 的返回值
//   - 用于通过 Source 安装程序时获取最新的 Tag
//
// 参数：
//   - body: API 响应数据
//
// 返回：
//   - 最新 Tag
//   - 错误信息
func GetLatestSourceTag(body []byte) (string, error) {
	// 解码 JSON 格式的返回值
	var datas any
	if err := json.Unmarshal(body, &datas); err != nil {
		return "", err
	}

	// 判断数据类型
	kind := reflect.ValueOf(datas).Kind()

	if kind == reflect.Slice { // '[{}]' 结构
		// 判断响应体长度
		length := len(datas.([]any))
		if length == 0 {
			return "", fmt.Errorf("Response body is empty")
		}
		// 获取最新版本 Tag ，适用于版本信息和 Tag 信息同步的
		latestTag := datas.([]any)[0].(map[string]any)["name"].(string)
		return latestTag, nil
	} else {
		return "", fmt.Errorf("Response body has unknown structure")
	}
}

// GetLatestSourceHash 解析 API 响应体，获取源代码的最新提交的 Hash
//
//   - 该函数解析的是 https://api.github.com/repos/{OWNER}/{REPO}/tags 的返回值
//   - 用于通过 Source 安装不带 Tag 的程序时获取最新提交的 Hash
//
// 参数：
//   - body: API 响应数据
//
// 返回：
//   - 最新提交的 Hash
//   - 错误信息
func GetLatestSourceHash(body []byte) (string, error) {
	// 解码 JSON 格式的返回值
	var datas any
	if err := json.Unmarshal(body, &datas); err != nil {
		return "", err
	}

	// 判断数据类型
	kind := reflect.ValueOf(datas).Kind()

	if kind == reflect.Map { // '{}' 结构
		// 判断响应体长度
		length := len(datas.(map[string]any))
		if length == 0 {
			return "", fmt.Errorf("Response body is empty")
		}
		// 获取文件 Hash ，适用于不带外部版本信息的
		LatestHash := datas.(map[string]any)["sha"].(string)
		return LatestHash, nil
	} else {
		return "", fmt.Errorf("Response body has unknown structure")
	}
}

// GetLatestSourceHashes 解析 Git Trees API 响应体，获取所有文件的 Hash
//
//   - 该函数解析的是 https://api.github.com/repos/{OWNER}/{REPO}/git/trees/{BRANCH}?recursive=1 的返回值
//   - 用于通过 Shell 安装脚本时一次性获取仓库内所有文件的 Hash
//
// 参数：
//   - body: API 响应数据
//
// 返回：
//   - 文件路径到 Hash 的映射
//   - 错误信息
func GetLatestSourceHashes(body []byte) (map[string]string, error) {
	// 解码 JSON 格式的返回值
	var datas struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
			SHA  string `json:"sha"`
		} `json:"tree"`
		Truncated bool `json:"truncated"`
	}
	if err := json.Unmarshal(body, &datas); err != nil {
		return nil, err
	}
	if len(datas.Tree) == 0 {
		return nil, fmt.Errorf("Response body is empty")
	}
	if datas.Truncated {
		return nil, fmt.Errorf("Response tree is truncated")
	}

	hashes := make(map[string]string, len(datas.Tree))
	for _, entry := range datas.Tree {
		if entry.Type == "blob" && entry.Path != "" && entry.SHA != "" {
			hashes[entry.Path] = entry.SHA
		}
	}
	return hashes, nil
}

// GetLatestReleaseTag 解析 API 响应体，获取 Release 的最新 Tag
//
//   - 该函数解析的是 https://api.github.com/repos/{OWNER}/{REPO}/releases/latest 的返回值
//   - 用于通过 Release 安装程序时获取最新版本的 Tag
//
// 参数：
//   - body: API 响应数据
//
// 返回：
//   - 最新 Release 的 Tag
//   - 错误信息
func GetLatestReleaseTag(body []byte) (string, error) {
	// 解码 JSON 格式的返回值
	var datas any
	if err := json.Unmarshal(body, &datas); err != nil {
		return "", err
	}

	// 判断数据类型
	kind := reflect.ValueOf(datas).Kind()

	if kind == reflect.Map { // '{}' 结构
		// 判断响应体长度
		length := len(datas.(map[string]any))
		if length == 0 {
			return "", fmt.Errorf("Response body is empty")
		}
		// 获取最新 Release 对应的 Tag
		latestTag := datas.(map[string]any)["tag_name"].(string)
		return latestTag, nil
	} else {
		return "", fmt.Errorf("Response body has unknown structure")
	}
}

// 要获取其信息的文件名
type FileName struct {
	ChecksumsFile string `json:"checksums"`
	ArchiveFile   string `json:"archive"`
}

// 存储多文件信息
type multipleFilesInfo struct {
	ChecksumsFileInfo singleFileInfo `json:"checksums_file_info"`
	ArchiveFileInfo   singleFileInfo `json:"archive_file_info"`
}

// 存储单文件信息
type singleFileInfo struct {
	Name          string  `json:"name"`
	Size          float64 `json:"size"`
	ContentType   string  `json:"content_type"`
	DownloadUrl   string  `json:"download_url"`
	DownloadCount float64 `json:"download_count"`
}

// GetReleaseFileInfo 解析 API 响应体，获取 Release 文件的信息
//
//   - 该函数解析的是 https://api.github.com/repos/{OWNER}/{REPO}/releases/latest 的返回值
//   - 用于通过 Release 安装程序时获取校验文件、压缩包等文件的信息
//
// 参数：
//   - body: API 响应数据
//   - fileName: 要获取其信息的文件名
//
// 返回：
//   - 多文件信息（包括文件名 Name 、文件大小 Size 、文件类型 ContentType 、下载链接 DownloadUrl 和下载次数 DownloadCount）
//   - 错误信息
func GetReleaseFileInfo(body []byte, fileName FileName) (multipleFilesInfo, error) {
	filesInfo := multipleFilesInfo{}      // 存储多文件信息
	checksumsFileInfo := singleFileInfo{} // 存储校验文件信息
	archiveFileInfo := singleFileInfo{}   // 存储压缩包信息

	// 解码 JSON 格式的返回值
	var datas any
	if err := json.Unmarshal(body, &datas); err != nil {
		return filesInfo, err
	}

	// 判断数据类型
	kind := reflect.ValueOf(datas).Kind()

	if kind == reflect.Map { // '{}' 结构
		// 判断响应体长度
		length := len(datas.(map[string]any))
		if length == 0 {
			return filesInfo, fmt.Errorf("Response body is empty")
		}
		// 获取最新 Release 的 Assets 信息，下载链接等包含在里面
		assets := datas.(map[string]any)["assets"].([]any)
		for _, asset := range assets {
			if asset.(map[string]any)["name"] == fileName.ChecksumsFile {
				checksumsFileInfo.Name = asset.(map[string]any)["name"].(string)
				checksumsFileInfo.Size = asset.(map[string]any)["size"].(float64)
				checksumsFileInfo.ContentType = asset.(map[string]any)["content_type"].(string)
				checksumsFileInfo.DownloadUrl = asset.(map[string]any)["browser_download_url"].(string)
				checksumsFileInfo.DownloadCount = asset.(map[string]any)["download_count"].(float64)
			}
			if asset.(map[string]any)["name"] == fileName.ArchiveFile {
				archiveFileInfo.Name = asset.(map[string]any)["name"].(string)
				archiveFileInfo.Size = asset.(map[string]any)["size"].(float64)
				archiveFileInfo.ContentType = asset.(map[string]any)["content_type"].(string)
				archiveFileInfo.DownloadUrl = asset.(map[string]any)["browser_download_url"].(string)
				archiveFileInfo.DownloadCount = asset.(map[string]any)["download_count"].(float64)
			}
		}
		filesInfo.ChecksumsFileInfo = checksumsFileInfo
		filesInfo.ArchiveFileInfo = archiveFileInfo
		return filesInfo, nil
	} else {
		return filesInfo, fmt.Errorf("Response body has unknown structure")
	}
}
