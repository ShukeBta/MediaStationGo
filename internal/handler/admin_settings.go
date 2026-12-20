package handler

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/ShukeBta/MediaStationGo/internal/model"
	"github.com/ShukeBta/MediaStationGo/internal/service"
)

type settingReq struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value"`
}

// Legacy activation rows can include keys and device IDs. Leave them at rest
// for old backups, but never expose them or accept edits through the settings API.
func isRetiredLicenseSetting(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	return key == "license" || strings.HasPrefix(key, "license.")
}

func listSettingsHandler(svc *service.Container) gin.HandlerFunc {
	return func(c *gin.Context) {
		settings, err := svc.Repo.Setting.All(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		settings = slices.DeleteFunc(settings, func(row model.Setting) bool { return isRetiredLicenseSetting(row.Key) })
		c.JSON(http.StatusOK, settings)
	}
}

func updateSettingHandler(svc *service.Container) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req settingReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if isRetiredLicenseSetting(req.Key) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "此授权设置已停用"})
			return
		}
		if req.Key == service.EmbyLibraryDisplaySettingKey {
			entries, err := service.DecodeEmbyLibraryDisplay(req.Value)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			libs, err := svc.Repo.Library.List(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			known := make(map[string]bool, len(libs))
			for _, lib := range libs {
				known[lib.ID] = true
			}
			for _, entry := range entries {
				if !known[entry.ID] {
					c.JSON(http.StatusBadRequest, gin.H{"error": "媒体库已变更，请重新打开弹窗"})
					return
				}
			}
			if entries != nil {
				canonical, _ := json.Marshal(entries)
				req.Value = string(canonical)
			}
		}
		if err := svc.Repo.Setting.Set(c.Request.Context(), req.Key, req.Value); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		service.ApplyRuntimeSetting(svc.Cfg, req.Key, req.Value)
		if svc.FFprobe != nil && (req.Key == "ffprobe.max_concurrent" || req.Key == "app.ffprobe_max_concurrent") {
			svc.FFprobe.SetMaxConcurrent(svc.Cfg.App.FFprobeMaxConcurrent)
		}
		if req.Key == "transcode.enabled" && !svc.Cfg.Transcoder.Enabled {
			svc.Transcoder.StopAll()
		}
		if req.Key == "transcode.hw_enabled" || req.Key == "transcode.hw_accel" || req.Key == "transcoder.hardware_accel" || req.Key == "transcoder.encoder" {
			svc.Transcoder.StopAll()
		}
		if req.Key == "cloud.auto_sync_enabled" && !service.ParseBoolSetting(req.Value, false) && svc.Scan != nil {
			_ = svc.Scan.CancelAllCloudScans()
		}
		c.Status(http.StatusNoContent)
	}
}

func recentLogsHandler(svc *service.Container) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := svc.Repo.Log.Recent(c.Request.Context(), 200)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, rows)
	}
}
