package http

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	maxVoiceFileBytes   = 256 * 1024 // 256 KB (enough for ~10s opus/aac voice clip)
	minVoiceDurationMs  = 500
	maxVoiceDurationMs  = 12000
	tableVoiceRetention = 24 * time.Hour
	dmVoiceRetention    = 30 * 24 * time.Hour
)

var (
	voiceDatePattern     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	voiceFilenamePattern = regexp.MustCompile(`^[a-f0-9]{16,32}\.(webm|m4a|ogg|mp3|wav)$`)
	voiceCleanerOnce     sync.Once
)

func resolveVoiceStorageDir() string {
	if custom := strings.TrimSpace(os.Getenv("MAJA_VOICE_DIR")); custom != "" {
		return custom
	}
	return filepath.Join("data", "voice")
}

func startVoiceRetentionCleaner(baseDir string) {
	voiceCleanerOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(6 * time.Hour)
			defer ticker.Stop()
			for range ticker.C {
				cleanupExpiredVoiceFiles(baseDir, time.Now())
			}
		}()
	})
}

func cleanupExpiredVoiceFiles(baseDir string, now time.Time) {
	scopes := map[string]time.Duration{
		"table": tableVoiceRetention,
		"dm":    dmVoiceRetention,
	}
	for scope, maxAge := range scopes {
		scopeDir := filepath.Join(baseDir, scope)
		entries, err := os.ReadDir(scopeDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			dayDir := filepath.Join(scopeDir, entry.Name())
			files, err := os.ReadDir(dayDir)
			if err != nil {
				continue
			}
			remaining := 0
			for _, f := range files {
				if f.IsDir() {
					continue
				}
				fullPath := filepath.Join(dayDir, f.Name())
				info, err := f.Info()
				if err != nil {
					remaining++
					continue
				}
				if now.Sub(info.ModTime()) > maxAge {
					_ = os.Remove(fullPath)
				} else {
					remaining++
				}
			}
			if remaining == 0 {
				_ = os.Remove(dayDir)
			}
		}
	}
}

func voiceExtFromMimeOrFilename(contentType string, filename string) (string, bool) {
	ct := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	switch ct {
	case "audio/webm", "video/webm":
		return ".webm", true
	case "audio/mp4", "audio/x-m4a", "audio/m4a", "audio/aac":
		return ".m4a", true
	case "audio/ogg", "application/ogg":
		return ".ogg", true
	case "audio/mpeg", "audio/mp3":
		return ".mp3", true
	case "audio/wav", "audio/x-wav", "audio/wave":
		return ".wav", true
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	switch ext {
	case ".webm", ".m4a", ".ogg", ".mp3", ".wav":
		return ext, true
	case ".mp4":
		return ".m4a", true
	}
	return "", false
}

func voiceMimeFromExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".webm":
		return "audio/webm"
	case ".m4a":
		return "audio/mp4"
	case ".ogg":
		return "audio/ogg"
	case ".mp3":
		return "audio/mpeg"
	case ".wav":
		return "audio/wav"
	default:
		return "application/octet-stream"
	}
}

func randomVoiceID() string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(buf)
}

// registerVoiceRoutes 注册短语音上传与静态拉取接口（严格要求登录账号，游客不可上传）。
func registerVoiceRoutes(router *gin.Engine, deps *Dependencies) {
	baseDir := resolveVoiceStorageDir()
	startVoiceRetentionCleaner(baseDir)

	router.POST("/api/voice/upload", func(c *gin.Context) {
		authUser := resolveAuthenticatedUser(c, deps)
		if authUser == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "仅登录账号支持发送短语音"})
			return
		}

		scope := strings.TrimSpace(c.PostForm("scope"))
		if scope == "" {
			scope = "table"
		}
		if scope != "table" && scope != "dm" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid voice scope"})
			return
		}

		durationMs := 1000
		if rawDur := strings.TrimSpace(c.PostForm("durationMs")); rawDur != "" {
			if parsed, err := strconv.Atoi(rawDur); err == nil {
				durationMs = parsed
			}
		}
		if durationMs < minVoiceDurationMs {
			durationMs = minVoiceDurationMs
		}
		if durationMs > maxVoiceDurationMs {
			durationMs = maxVoiceDurationMs
		}

		fileHeader, err := c.FormFile("file")
		if err != nil || fileHeader == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "缺少语音文件"})
			return
		}
		if fileHeader.Size <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "语音文件为空"})
			return
		}
		if fileHeader.Size > maxVoiceFileBytes {
			c.JSON(http.StatusBadRequest, gin.H{"error": "语音文件过大，请控制在 10 秒以内"})
			return
		}

		ext, ok := voiceExtFromMimeOrFilename(fileHeader.Header.Get("Content-Type"), fileHeader.Filename)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的语音格式"})
			return
		}

		src, err := fileHeader.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取语音文件失败"})
			return
		}
		defer src.Close()

		data, err := io.ReadAll(io.LimitReader(src, maxVoiceFileBytes+1))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取语音内容失败"})
			return
		}
		if len(data) == 0 || len(data) > maxVoiceFileBytes {
			c.JSON(http.StatusBadRequest, gin.H{"error": "语音文件大小超出限制"})
			return
		}

		dateFolder := time.Now().UTC().Format("2006-01-02")
		filename := randomVoiceID() + ext
		targetDir := filepath.Join(resolveVoiceStorageDir(), scope, dateFolder)
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建语音目录失败"})
			return
		}
		targetPath := filepath.Join(targetDir, filename)
		if err := os.WriteFile(targetPath, data, 0o644); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存语音文件失败"})
			return
		}

		audioURL := "/api/voice/files/" + scope + "/" + dateFolder + "/" + filename
		c.JSON(http.StatusCreated, gin.H{
			"audioUrl":   audioURL,
			"durationMs": durationMs,
		})
	})

	router.GET("/api/voice/files/:scope/:date/:filename", func(c *gin.Context) {
		scope := c.Param("scope")
		dateFolder := c.Param("date")
		filename := c.Param("filename")
		if (scope != "table" && scope != "dm") ||
			!voiceDatePattern.MatchString(dateFolder) ||
			!voiceFilenamePattern.MatchString(filename) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid voice path"})
			return
		}

		fullPath := filepath.Join(resolveVoiceStorageDir(), scope, dateFolder, filename)
		data, err := os.ReadFile(fullPath)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "语音已过期或不存在"})
			return
		}
		c.Header("Cache-Control", "public, max-age=86400")
		c.Data(http.StatusOK, voiceMimeFromExt(filepath.Ext(filename)), data)
	})
}
