package main

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/synthesio/zcalendar"
)

type Scheduler struct {
	jobs      []Job
	client    *HTTPClient
	logger    *slog.Logger
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	execMutex sync.Mutex
}

func NewScheduler(jobs []Job, client *HTTPClient, logger *slog.Logger) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{
		jobs:   jobs,
		client: client,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
	}
}

func (s *Scheduler) Start() {
	s.logger.Info("Starting scheduler")

	for _, job := range s.jobs {
		s.wg.Add(1)
		go s.scheduleJob(job)
	}
}

func (s *Scheduler) Stop() {
	s.logger.Info("Stopping scheduler")
	s.cancel()
	s.wg.Wait()
}

func (s *Scheduler) scheduleJob(job Job) {
	defer s.wg.Done()

	schedule, err := zcalendar.Parse(job.Schedule)
	if err != nil {
		s.logger.Error("Failed to parse schedule", "job", job.Name, "schedule", job.Schedule, "error", err.Error())
		return
	}

	s.logger.Info("Job scheduled", "job", job.Name, "schedule", job.Schedule)

	// Get the first execution time
	currentTime := time.Now()
	next, ok := schedule.Next(currentTime)
	if !ok {
		s.logger.Error("No next execution time found", "job", job.Name)
		return
	}

	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			waitDuration := time.Until(next)
			s.logger.Debug("Job waiting", "job", job.Name, "next", next, "wait", waitDuration)

			timer := time.NewTimer(waitDuration)
			select {
			case <-s.ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
				s.executeJob(job)

				// Calculate next execution time from the time we just executed
				// This prevents drift from job execution time
				next, ok = schedule.Next(next)
				if !ok {
					s.logger.Error("No next execution time found", "job", job.Name)
					return
				}
			}
		}
	}
}

func (s *Scheduler) executeJob(job Job) {
	s.logger.Info("Job ready to execute, waiting for lock", "job", job.Name)

	// Acquire global execution lock to prevent concurrent job execution
	s.execMutex.Lock()
	defer s.execMutex.Unlock()

	s.logger.Info("Job lock acquired, executing job", "job", job.Name)

	err := s.client.Execute(job)
	if err != nil {
		s.logger.Error("Job execution failed", "job", job.Name, "error", err.Error())
	} else {
		s.logger.Info("Job executed successfully", "job", job.Name)
	}

	s.logger.Info("Job lock released", "job", job.Name)
}
