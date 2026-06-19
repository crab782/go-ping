package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"check-go-env/models"
	"check-go-env/repository"

	"github.com/robfig/cron/v3"
)

type ScanScheduler interface {
	Start()
	Stop()
	AddSchedule(ctx context.Context, schedule *models.AutoScanSchedule) error
	UpdateSchedule(ctx context.Context, schedule *models.AutoScanSchedule) error
	RemoveSchedule(ctx context.Context, id uint) error
	ToggleSchedule(ctx context.Context, id uint, active bool) error
	ListSchedules(ctx context.Context) ([]models.AutoScanSchedule, error)
}

type scheduledTask struct {
	schedule *models.AutoScanSchedule
	jobID    cron.EntryID
	nextRun  time.Time
}

type ScanSchedulerImpl struct {
	scanService  ScanService
	scheduleRepo repository.AutoScanScheduleRepository
	mu           sync.Mutex
	schedulers   map[uint]*scheduledTask
	cron         *cron.Cron
}

func NewScanScheduler(
	scanService ScanService,
	scheduleRepo repository.AutoScanScheduleRepository,
) ScanScheduler {
	return &ScanSchedulerImpl{
		scanService:  scanService,
		scheduleRepo: scheduleRepo,
		schedulers:   make(map[uint]*scheduledTask),
		cron:         cron.New(cron.WithSeconds()),
	}
}

func (s *ScanSchedulerImpl) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.cron.Start()

	ctx := context.Background()
	schedules, err := s.scheduleRepo.GetActive(ctx)
	if err != nil {
		return
	}

	for i := range schedules {
		schedule := &schedules[i]
		if err := s.addToScheduler(schedule); err != nil {
			continue
		}
	}
}

func (s *ScanSchedulerImpl) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.cron.Stop()

	for _, task := range s.schedulers {
		if task.jobID != 0 {
			s.cron.Remove(task.jobID)
		}
	}

	s.schedulers = make(map[uint]*scheduledTask)
}

func (s *ScanSchedulerImpl) AddSchedule(ctx context.Context, schedule *models.AutoScanSchedule) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.scheduleRepo.Create(ctx, schedule); err != nil {
		return err
	}

	if !schedule.IsActive {
		return nil
	}

	return s.addToScheduler(schedule)
}

func (s *ScanSchedulerImpl) UpdateSchedule(ctx context.Context, schedule *models.AutoScanSchedule) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return err
	}

	if task, exists := s.schedulers[schedule.ID]; exists {
		if task.jobID != 0 {
			s.cron.Remove(task.jobID)
		}
		delete(s.schedulers, schedule.ID)
	}

	if schedule.IsActive {
		return s.addToScheduler(schedule)
	}

	return nil
}

func (s *ScanSchedulerImpl) RemoveSchedule(ctx context.Context, id uint) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task, exists := s.schedulers[id]; exists {
		if task.jobID != 0 {
			s.cron.Remove(task.jobID)
		}
		delete(s.schedulers, id)
	}

	return s.scheduleRepo.Delete(ctx, id)
}

func (s *ScanSchedulerImpl) ToggleSchedule(ctx context.Context, id uint, active bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	schedule, err := s.scheduleRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	schedule.IsActive = active
	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return err
	}

	if active {
		return s.addToScheduler(schedule)
	}

	if task, exists := s.schedulers[id]; exists {
		if task.jobID != 0 {
			s.cron.Remove(task.jobID)
		}
		delete(s.schedulers, id)
	}

	return nil
}

func (s *ScanSchedulerImpl) ListSchedules(ctx context.Context) ([]models.AutoScanSchedule, error) {
	return s.scheduleRepo.List(ctx)
}

func (s *ScanSchedulerImpl) addToScheduler(schedule *models.AutoScanSchedule) error {
	var cronSpec string

	if schedule.CronExpression != nil && *schedule.CronExpression != "" {
		cronSpec = *schedule.CronExpression
	} else if schedule.IntervalSeconds != nil && *schedule.IntervalSeconds > 0 {
		cronSpec = fmt.Sprintf("@every %ds", *schedule.IntervalSeconds)
	} else {
		return fmt.Errorf("invalid schedule: no cron expression or interval")
	}

	task := &scheduledTask{
		schedule: schedule,
	}

	jobID, err := s.cron.AddFunc(cronSpec, func() {
		s.executeJob(schedule)
	})
	if err != nil {
		return err
	}

	task.jobID = jobID
	task.nextRun = s.cron.Entry(jobID).Next

	s.schedulers[schedule.ID] = task

	schedule.LastRunAt = nil
	schedule.NextRunAt = &task.nextRun
	_ = s.scheduleRepo.Update(context.Background(), schedule)

	return nil
}

func (s *ScanSchedulerImpl) executeJob(schedule *models.AutoScanSchedule) {
	ctx := context.Background()

	opts := ScanOptions{
		IPRange:   schedule.IPRange,
		Timeout:   1000,
		Workers:   50,
		TriggeredBy: "auto",
	}

	_, _ = s.scanService.StartScan(ctx, opts)

	now := time.Now()
	schedule.LastRunAt = &now

	s.mu.Lock()
	if task, exists := s.schedulers[schedule.ID]; exists {
		task.nextRun = s.cron.Entry(task.jobID).Next
		schedule.NextRunAt = &task.nextRun
	}
	s.mu.Unlock()

	_ = s.scheduleRepo.Update(ctx, schedule)
}
