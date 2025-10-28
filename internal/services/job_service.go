package services

import (
	"backup-agent/internal/interfaces"
	"backup-agent/internal/models"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type JobService struct {
	queue   interfaces.MessageQueue
	backup  *BackupService
	agentID string
}

func NewJobService(queue interfaces.MessageQueue, backup *BackupService, agentID string) *JobService {
	return &JobService{
		queue:   queue,
		backup:  backup,
		agentID: agentID,
	}
}

func (s *JobService) RegisterJob(message *models.JobMessage) (string, error) {
	jobUUID := uuid.New().String()

	jobMessage := models.JobMessage{
		UUID:         jobUUID,
		JobID:        message.JobID,
		Action:       message.Action,
		AgentID:      s.agentID,
		InstanceID:   message.InstanceID,
		InstanceName: message.InstanceName,
		State:        "registered",
		Storage:      message.Storage,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	logrus.WithFields(logrus.Fields{
		"job_uuid": jobUUID,
		"agent_id": s.agentID,
		"action":   message.Action,
	}).Info("job registered")

	payload, err := json.Marshal(jobMessage)
	if err != nil {
		return "", fmt.Errorf("failed to marshal job message: %w", err)
	}

	if err := s.queue.Publish("jobs", payload); err != nil {
		return "", fmt.Errorf("failed to publish job message: %w", err)
	}

	return jobUUID, nil
}

func (s *JobService) ProcessJob(jobMessage *models.JobMessage) error {
	if jobMessage.AgentID != s.agentID {
		logrus.WithFields(logrus.Fields{
			"job_uuid":         jobMessage.UUID,
			"job_agent_id":     jobMessage.AgentID,
			"current_agent_id": s.agentID,
		}).Info("job not assigned to this agent, skipping")
		return nil
	}

	logrus.WithFields(logrus.Fields{
		"job_uuid": jobMessage.UUID,
		"agent_id": jobMessage.AgentID,
		"state":    jobMessage.State,
	}).Info("processing job")

	switch jobMessage.State {
	case "registered":
		return s.handleBackupRegisteredJob(jobMessage)
	case "processing":
		return s.handleBackupProcessingJob(jobMessage)
	case "transferring":
		return s.handleBackupTransferringJob(jobMessage)
	case "finalizing":
		return s.handleBackupFinalizeJob(jobMessage)
	case "completed":
		return s.handleBackupCompleted(jobMessage)
	case "error":
		return s.handleBackupError(jobMessage)
	default:
		logrus.WithField("job-state", jobMessage.State).Info("unknown job state")
		return nil
	}
}

func (s *JobService) handleBackupRegisteredJob(jobMessage *models.JobMessage) error {
	job := JobFromMessage(jobMessage)

	if err := s.backup.CreateBackup(job); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	job.State = "processing"
	job.UpdatedAt = time.Now()
	msg := JobMessageFromJob(job)
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal job message: %w", err)
	}

	if err := s.queue.Publish("jobs", payload); err != nil {
		return fmt.Errorf("failed to publish job message: %w", err)
	}

	return nil
}

func (s *JobService) handleBackupProcessingJob(jobMessage *models.JobMessage) error {
	job := JobFromMessage(jobMessage)

	if err := s.backup.ProcessBackup(job); err != nil {
		return fmt.Errorf("failed to process backup: %w", err)
	}

	logrus.WithField("job-id", jobMessage.UUID).Info("job processed successfully")

	job.State = "transferring"
	job.UpdatedAt = time.Now()

	msg := JobMessageFromJob(job)

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal job message: %w", err)
	}

	if err := s.queue.Publish("jobs", payload); err != nil {
		return fmt.Errorf("failed to publish job message: %w", err)
	}
	return nil
}

func (s *JobService) handleBackupTransferringJob(jobMessage *models.JobMessage) error {
	job := JobFromMessage(jobMessage)

	if err := s.backup.TransferBackup(job); err != nil {
		return fmt.Errorf("failed to transfer backup: %w", err)
	}

	jobMessage.State = "finalizing"
	jobMessage.UpdatedAt = time.Now()

	payload, err := json.Marshal(jobMessage)
	if err != nil {
		return fmt.Errorf("failed to marshal job message: %w", err)
	}

	if err := s.queue.Publish("jobs", payload); err != nil {
		return fmt.Errorf("failed to publish job message: %w", err)
	}
	return nil
}

func (s *JobService) handleBackupFinalizeJob(jobMessage *models.JobMessage) error {
	job := JobFromMessage(jobMessage)

	if err := s.backup.FinalizeBackup(job); err != nil {
		return fmt.Errorf("failed to finalize backup: %w", err)
	}

	jobMessage.State = "completed"
	jobMessage.UpdatedAt = time.Now()

	payload, err := json.Marshal(jobMessage)
	if err != nil {
		return fmt.Errorf("failed to marshal job message: %w", err)
	}

	if err := s.queue.Publish("jobs", payload); err != nil {
		return fmt.Errorf("failed to publish job message: %w", err)
	}

	return nil
}

func (s *JobService) handleBackupCompleted(jobMessage *models.JobMessage) error {
	logrus.WithField("job-uuid", jobMessage.UUID).Info("job completed successfully")

	return nil
}

func (s *JobService) handleBackupError(jobMessage *models.JobMessage) error {
	jobMessage.State = "error"
	jobMessage.UpdatedAt = time.Now()

	logrus.WithField("job-uuid", jobMessage.UUID).Error("job failed")

	return nil
}

func JobFromMessage(jobMessage *models.JobMessage) *models.Job {
	return &models.Job{
		UUID:         jobMessage.UUID,
		JobID:        jobMessage.JobID,
		Action:       jobMessage.Action,
		InstanceID:   jobMessage.InstanceID,
		InstanceName: jobMessage.InstanceName,
		State:        jobMessage.State,
		Storage:      jobMessage.Storage,
		Backup:       jobMessage.Backup,
		CreatedAt:    jobMessage.CreatedAt,
		UpdatedAt:    jobMessage.UpdatedAt,
		AgentID:      jobMessage.AgentID,
	}
}

func JobMessageFromJob(job *models.Job) *models.JobMessage {
	return &models.JobMessage{
		UUID:         job.UUID,
		AgentID:      job.AgentID,
		JobID:        job.JobID,
		Action:       job.Action,
		InstanceID:   job.InstanceID,
		InstanceName: job.InstanceName,
		State:        job.State,
		Storage:      job.Storage,
		Backup:       job.Backup,
		CreatedAt:    job.CreatedAt,
		UpdatedAt:    job.UpdatedAt,
	}
}
