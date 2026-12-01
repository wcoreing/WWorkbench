package store

import (
	"strings"

	"github.com/google/uuid"
)

const (
	KeyCursorCloudRedisURL       = "cursor_cloud_redis_url"
	KeyCursorCloudWorkerEnabled  = "cursor_cloud_worker_enabled"
	KeyCursorCloudStream         = "cursor_cloud_stream"
	KeyCursorCloudGroup          = "cursor_cloud_group"
	KeyCursorCloudDeviceID       = "cursor_cloud_device_id"
)

// CursorCloudConfig 云出队连接与 Worker 开关。
type CursorCloudConfig struct {
	RedisURL       string `json:"redisUrl"`
	WorkerEnabled  bool   `json:"workerEnabled"`
	Stream         string `json:"stream"`
	Group          string `json:"group"`
	DeviceID       string `json:"deviceId"`
}

// GetCursorCloudConfig 读取云出队配置。
func (s *Store) GetCursorCloudConfig() CursorCloudConfig {
	url, _ := s.GetAppSetting(KeyCursorCloudRedisURL)
	en, _ := s.GetAppSetting(KeyCursorCloudWorkerEnabled)
	stream, _ := s.GetAppSetting(KeyCursorCloudStream)
	group, _ := s.GetAppSetting(KeyCursorCloudGroup)
	device, _ := s.GetAppSetting(KeyCursorCloudDeviceID)
	if strings.TrimSpace(device) == "" {
		device = uuid.NewString()
		_ = s.SetAppSetting(KeyCursorCloudDeviceID, device)
	}
	workerOn := true
	if en == "0" || strings.EqualFold(en, "false") {
		workerOn = false
	}
	// 未显式写过：默认开启本机 Drain（WWB 侧栏 Agent 消费，不依赖 Cursor 对话）
	if en == "" {
		workerOn = true
	}
	return CursorCloudConfig{
		RedisURL:      strings.TrimSpace(url),
		WorkerEnabled: workerOn,
		Stream:        strings.TrimSpace(stream),
		Group:         strings.TrimSpace(group),
		DeviceID:      device,
	}
}

// SaveCursorCloudConfig 保存云出队配置。
func (s *Store) SaveCursorCloudConfig(in CursorCloudConfig) error {
	if err := s.SetAppSetting(KeyCursorCloudRedisURL, strings.TrimSpace(in.RedisURL)); err != nil {
		return err
	}
	val := "1"
	if !in.WorkerEnabled {
		val = "0"
	}
	if err := s.SetAppSetting(KeyCursorCloudWorkerEnabled, val); err != nil {
		return err
	}
	if err := s.SetAppSetting(KeyCursorCloudStream, strings.TrimSpace(in.Stream)); err != nil {
		return err
	}
	if err := s.SetAppSetting(KeyCursorCloudGroup, strings.TrimSpace(in.Group)); err != nil {
		return err
	}
	if id := strings.TrimSpace(in.DeviceID); id != "" {
		if err := s.SetAppSetting(KeyCursorCloudDeviceID, id); err != nil {
			return err
		}
	}
	return nil
}
