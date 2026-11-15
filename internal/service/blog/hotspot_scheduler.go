package blog

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/global/logging/log"
)

// ==================== 技术热点：进程内调度 ====================
// 设计文档：docs/hotspot_design.md 第 6 节。
// 每 10 分钟 tick：
//  1) settings.enabled 且今天已到 schedule_time 且当日无 success/partial 运行 → 触发（trigger=schedule）
//  2) 当日 failed 且 retry_count<2 且距上次尝试 ≥10 分钟 → 重试（trigger=retry）
//  3) 归档过期条目、清理过期运行记录
//
// 时区：time.LoadLocation(settings.timezone)（main 已 `_ "time/tzdata"` 保证容器内可用）；
// 加载失败回退 UTC。仅支持生成当天，不支持历史回填。

const (
	hotspotTickInterval = 10 * time.Minute
	hotspotStartDelay   = 30 * time.Second // 启动后稍等，避开启动高峰（与平台快照采样一致）
)

// StartHotspotScheduler 启动热点采集调度协程（app 启动时调用一次）
func StartHotspotScheduler(db *gorm.DB) {
	go func() {
		time.Sleep(hotspotStartDelay)
		svc := NewService(db)
		// 一次性迁移：opensource 不再作为领域（幂等）
		svc.migrateHotspotOpensourceDomain(context.Background())
		for {
			func() {
				defer func() {
					if r := recover(); r != nil {
						log.Error("热点调度 tick panic", zap.Any("recover", r))
					}
				}()
				svc.HotspotSchedulerTick(context.Background())
			}()
			time.Sleep(hotspotTickInterval)
		}
	}()
}

// HotspotSchedulerTick 单次调度：过期清理 + 到点触发 + 失败重试
func (s *Service) HotspotSchedulerTick(ctx context.Context) {
	row, err := s.ensureHotspotSettings(ctx)
	if err != nil {
		log.Warn("热点调度读取设置失败", zap.Error(err))
		return
	}

	// 清理：归档过期条目、删除过期运行记录（失败仅记日志，不阻断调度）
	if _, err := s.ArchiveExpiredHotspotItems(ctx, row.RetainDays); err != nil {
		log.Warn("归档过期热点条目失败", zap.Error(err))
	}
	if _, err := s.CleanupExpiredHotspotRuns(ctx); err != nil {
		log.Warn("清理过期热点运行记录失败", zap.Error(err))
	}

	// 未启用时只做清理，不触发采集
	if !row.Enabled {
		return
	}

	loc := hotspotLocation(row.Timezone)
	now := time.Now().In(loc)
	today := now.Format("2006-01-02")

	var todayRun domain.BlogHotspotRun
	err = s.db.WithContext(ctx).Where("run_date = ?", today).First(&todayRun).Error
	if err != nil {
		// 当日无记录：已到计划时间则触发
		if hotspotPassedSchedule(now, row.ScheduleTime) {
			log.Info("热点调度触发今日采集", zap.String("date", today))
			if _, err := s.RunHotspotCollection(ctx, today, domain.HotspotTriggerSchedule); err != nil {
				log.Warn("热点调度触发失败", zap.Error(err))
			}
		}
		return
	}

	switch todayRun.Status {
	case domain.HotspotRunRunning:
		// 正在运行（含手动触发），跳过
	case domain.HotspotRunFailed:
		// 失败重试：retry_count<2 且距上次尝试 ≥10 分钟
		if todayRun.RetryCount < hotspotRetryMax && hotspotRetryDue(&todayRun, now) {
			log.Info("热点调度重试今日采集",
				zap.String("date", today), zap.Int("retry", todayRun.RetryCount+1))
			if _, err := s.RunHotspotCollection(ctx, today, domain.HotspotTriggerRetry); err != nil {
				log.Warn("热点调度重试失败", zap.Error(err))
			}
		}
	default:
		// success / partial：今日已完成
	}
}

// hotspotPassedSchedule 当前时刻（设置时区）是否已过每日计划时间
func hotspotPassedSchedule(now time.Time, scheduleTime string) bool {
	hh, mm, ok := parseHotspotSchedule(scheduleTime)
	if !ok {
		return false
	}
	return now.Hour()*60+now.Minute() >= hh*60+mm
}

// parseHotspotSchedule 解析 HH:MM
func parseHotspotSchedule(scheduleTime string) (int, int, bool) {
	if !hotspotScheduleRe.MatchString(scheduleTime) {
		return 0, 0, false
	}
	var hh, mm int
	if _, err := fmt.Sscanf(scheduleTime, "%d:%d", &hh, &mm); err != nil {
		return 0, 0, false
	}
	return hh, mm, true
}

// hotspotRetryDue 是否到了重试时机（以结束时间为准，未结束时用开始时间）
func hotspotRetryDue(run *domain.BlogHotspotRun, now time.Time) bool {
	last := run.StartedAt
	if run.FinishedAt != nil {
		last = *run.FinishedAt
	}
	return now.Sub(last) >= hotspotRetryBackoff
}
