package interfaces

import (
	"backup-agent/internal/models"
	"context"
)

type OvirtClient interface {
	Initialize() error
	Close() error
	RunBackup(vmID string, diskIDs []string) (string, error)
	FinalizeBackup(vmID, backupID string) error
	CreateBackupImageTransfer(backupID, diskID string) (string, string, string, error)
	GetBackupParts(vmID string) ([]string, error)
	WaitBackupPhase(vmID, backupID, targetPhase string) error
	WaitImageTransferPhase(transferID, targetPhase string) error
	FinalizeImageTransfer(transferID string) error
}

type MessageQueue interface {
	Initialize() error
	Close() error
	Consume(ctx context.Context, queueName string, handler func([]byte) error) error
	Publish(queueName string, message []byte) error
}

type BackupService interface {
	CreateBackup(job *models.Job) error
	ProcessBackup(job *models.Job) error
	TransferBackup(job *models.Job) error
	GetBackupByJobID(job *models.Job) (*models.Backup, error)
	Stream(job *models.Job) error
}

type JobService interface {
	RegisterJob(message *models.JobMessage) (string, error)
	ProcessJob(jobMessage *models.JobMessage) error
}
