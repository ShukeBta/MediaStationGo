// Package service — periodic scheduled jobs.
//
// SchedulerService runs recurring background jobs that keep the
// library up-to-date without operator intervention:
//
//	library_scan      every 24 h  — optional full re-scan for local libraries;
//	                                  filesystem watchers handle normal changes.
//	cloud_sync        low frequency — optional cloud library sync.
//	cloud_upload      low frequency — optional local-to-cloud metadata upload.
//	organize_source   opt-in        — organize the configured staging folder.
//	transcode_cleanup every 24 h   — purge HLS transcode artefacts
//	                                  older than 24 h.
//	recycle_purge     every 24 h   — empty the recycle bin of rows
//	                                  soft-deleted more than 30 days
//	                                  ago.
//
// Each job runs at most once at a time (an in-flight run blocks the
// next tick). All work happens on a long-lived background context so
// the operator can keep clicking around the UI while the watchdog runs.
package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/ShukeBta/MediaStationGo/internal/repository"
)

// SchedulerService runs the periodic jobs.
type SchedulerService struct {
	doubanScraper    *ScraperService
	log              *zap.Logger
	repo             *repository.Container
	scanner          *ScannerService
	transcoder       *TranscoderService
	organizer        *OrganizerService
	organizePipeline *OrganizePipelineService
	storageCfg       *StorageConfigService
	adult            *AdultProvider
	discover         *DiscoverService
	hub              *Hub
	tasks            *TaskTrackerService
	tmdbCatalog      *TMDbCatalogService
	cacheDir         string
	now              func() time.Time

	mu           sync.Mutex
	stopCh       chan struct{}
	jobs         []*scheduledJob
	runCtx       context.Context
	runCancel    context.CancelFunc
	detachParent func() bool
	workers      sync.WaitGroup // scheduler loops and admitted runs; additions are guarded by mu
	stopped      bool
}

var (
	ErrSchedulerJobNotFound       = errors.New("scheduled job not found")
	ErrSchedulerJobAlreadyRunning = errors.New("scheduled job already running")
)

func (s *SchedulerService) SetTaskTracker(tasks *TaskTrackerService) {
	s.tasks = tasks
}

func (s *SchedulerService) SetOrganizePipeline(pipeline *OrganizePipelineService) {
	s.organizePipeline = pipeline
}

func (s *SchedulerService) SetAdultProvider(adult *AdultProvider) {
	s.adult = adult
}

func (s *SchedulerService) SetDiscover(discover *DiscoverService) {
	s.discover = discover
}

// scheduledJob is one recurring task.
type scheduledJob struct {
	name     string
	interval time.Duration
	run      func(ctx context.Context) error
	lastRun  time.Time
	lastErr  string
	running  bool
	started  time.Time
}

type schedulerManualRunKey struct{}

const (
	localLastPeriodicScanDateKey   = "scan.last_periodic_date"
	cloudAutoSyncCompletedDateForm = "2006-01-02"
)

// NewSchedulerService is the constructor.
func NewSchedulerService(
	log *zap.Logger,
	repo *repository.Container,
	scanner *ScannerService,
	transcoder *TranscoderService,
	organizer *OrganizerService,
	storageCfg *StorageConfigService,
	hub *Hub,
	cacheDir string,
) *SchedulerService {
	runCtx, runCancel := context.WithCancel(context.Background())
	return &SchedulerService{
		runCtx: runCtx, runCancel: runCancel,
		log:        log,
		repo:       repo,
		scanner:    scanner,
		transcoder: transcoder,
		organizer:  organizer,
		storageCfg: storageCfg,
		hub:        hub,
		cacheDir:   cacheDir,
		now:        time.Now,
		stopCh:     make(chan struct{}),
	}
}

// Start kicks off every job in its own goroutine and returns immediately.
func (s *SchedulerService) Start(ctx context.Context) {
	s.mu.Lock()
	if s.stopped || len(s.jobs) > 0 {
		s.mu.Unlock()
		return
	}
	s.jobs = []*scheduledJob{
		{name: "tmdb_episode_recheck", interval: 6 * time.Hour, run: s.jobTMDbEpisodeRecheck},
		{name: "tmdb_snapshot_backfill", interval: 24 * time.Hour, run: s.jobTMDbSnapshotBackfill},
		{name: "douban_enrichment", interval: 24 * time.Hour, run: s.jobDoubanEnrichment},
		{
			name:     "library_scan",
			interval: 24 * time.Hour,
			run:      s.jobScanLibraries,
		},
		{
			name:     "cloud_sync",
			interval: s.cloudSyncInterval(ctx),
			run:      s.jobSyncCloudLibraries,
		},
		{
			name:     "cloud_upload",
			interval: s.cloudUploadInterval(ctx),
			run:      s.jobUploadLocalToCloud,
		},
		{
			name:     "organize_source",
			interval: s.organizeSourceInterval(ctx),
			run:      s.jobOrganizeSource,
		},
		{
			name:     "transcode_cleanup",
			interval: 24 * time.Hour,
			run:      s.jobCleanTranscodeCache,
		},
		{
			name:     "recycle_purge",
			interval: 24 * time.Hour,
			run:      s.jobPurgeRecycleBin,
		},
		{
			name:     "fd2ppv_session_check",
			interval: fd2PPVSessionCheckInterval,
			run:      s.jobCheckFD2PPVSession,
		},
		{
			name:     "javdb_session_check",
			interval: javDBSessionCheckInterval,
			run:      s.jobCheckJavDBSession,
		},
		{
			name:     "adult_discover_refresh",
			interval: 24 * time.Hour,
			run:      s.jobRefreshAdultDiscover,
		},
	}
	jobs := append([]*scheduledJob(nil), s.jobs...)
	// Reserve every loop before unlocking so Stop cannot overtake dispatch.
	s.workers.Add(len(jobs))
	if s.runCancel != nil {
		s.detachParent = context.AfterFunc(ctx, s.runCancel)
	}
	s.mu.Unlock()
	for _, j := range jobs {
		initialDelay := 15 * time.Second
		if j.name == "library_scan" || j.name == "organize_source" || j.name == "tmdb_episode_recheck" || j.name == "tmdb_snapshot_backfill" {
			// 重启后不立即整库重扫/整理下载目录：更新窗口恰是登录高峰，
			// 15 秒即全量 walk + ffprobe 曾把 CPU/磁盘打满导致无法登录。
			// 首轮等满一个完整周期再跑，平时节奏不变。
			initialDelay = j.interval
		} else if j.name == "adult_discover_refresh" {
			initialDelay = nextAdultDiscoverRefreshDelay(s.currentTime())
		}
		go func() {
			defer s.workers.Done()
			s.loopWithInitialDelay(ctx, j, initialDelay)
		}()
	}
}

// Stop cancels recurring and manually triggered jobs, then waits for their
// loops and in-flight runs to finish using the scheduler's dependencies.
func (s *SchedulerService) Stop() {
	s.mu.Lock()
	if !s.stopped {
		s.stopped = true
		if s.detachParent != nil {
			s.detachParent()
			s.detachParent = nil
		}
		if s.runCancel != nil {
			s.runCancel()
		}
		if s.stopCh != nil {
			close(s.stopCh)
		}
	}
	s.mu.Unlock()
	s.workers.Wait()
}
